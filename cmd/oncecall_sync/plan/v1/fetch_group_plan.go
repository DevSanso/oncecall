package plan

import (
	"context"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/global/manage"
	"oncecall/cmd/oncecall_sync/state"
	conntype "oncecall/connpool/types"
	"oncecall/errgen"
	"oncecall/extension/log"
	"oncecall/extension/metric"
	"oncecall/utils/generic"
	"strings"

	"oncecall/utils"
	"sync"
	"sync/atomic"
	"time"
)

type fetchGroupPlanV1 struct {
	name string

	initVal struct {
		sharedStateCtx    context.Context
		metricSet         metric.MetricSetExtension[float64]
		planLog           log.LoggerLogExtension[any]
		initFlag          atomic.Bool
		once              sync.Once
		useConf           cfg.PlanConfig
		cacheSQL          sqlCacheMap
		initGroupReadFlag *generic.SyncMap[string, time.Time]
		initSyncFlag      atomic.Bool

		syncPool   conntype.ConnPool
		groupState state.SharedState
	}
}

func (p *fetchGroupPlanV1) Close() error {
	p.initVal.metricSet.DeleteFromName(p.name)
	return nil
}

func (p *fetchGroupPlanV1) Init(name string, s state.SharedGroupCtlGetter, met metric.MetricExtension[float64], planLog log.LoggerLogExtension[any], pConf cfg.PlanConfig) error {
	if p.initVal.initFlag.Load() {
		return errgen.ErrG.NewError(nil, "already init")
	}
	var err error = nil

	if pConf.FetchGroup == nil {
		return errgen.ErrG.NewError(nil, "Group Plan Config is nil")
	}

	conf := pConf.FetchGroup

	p.initVal.once.Do(func() {
		p.initVal.metricSet = met
		p.name = name
		p.initVal.planLog = planLog

		cacheSQL, sqlErr := newSQLCacheMap(s.GetContext(), met, planLog)
		if sqlErr != nil {
			err = errgen.ErrG.NewError(sqlErr, "create failed cacheSQL")
			return
		}
		p.initVal.cacheSQL = cacheSQL

		shared := s.Get(config.SyncGroup)
		if shared == nil {
			err = errgen.ErrG.NewError(nil, "not exists sync group %s", config.SyncGroup)
			return
		}

		syncP, syncErr := shared.GetConnPool(config.SyncIdent)
		if syncErr != nil {
			err = errgen.ErrG.NewError(nil, "not find sync pool %s", syncErr)
			return
		}

		p.initVal.groupState = s.Get(conf.Group)
		if p.initVal.groupState == nil {
			err = errgen.ErrG.NewError(nil, "not exists group %s", conf.Group)
			return
		}
		p.initVal.initGroupReadFlag = generic.NewGenericSyncMap[string, time.Time]()
		p.initVal.sharedStateCtx = s.GetContext()
		p.initVal.syncPool = syncP
		p.initVal.useConf = pConf
		p.initVal.initFlag.Store(true)
	})

	return err
}

func (p *fetchGroupPlanV1) initSelf(_ string, planState *PlanState) error {
	ctx := planState.ctx
	if p.initVal.initSyncFlag.Load() {
		return nil
	}

	initConf := p.initVal.useConf.FetchGroup.Init

	if initConf == nil || initConf.Self == nil {
		return nil
	}

	for _, initQuery := range initConf.Self {
		data, _, _, triggerErr := p.initVal.syncPool.RunQuery(ctx, &conntype.QueryArgs{
			Query:         initQuery.TriggerQuery,
			Args:          nil,
			IsTransaction: false,
		})

		if triggerErr != nil {
			return errgen.ErrG.NewError(triggerErr, "self init failed, trigger query failed")
		}

		if len(data) <= 0 {
			continue
		}

		initErr := p.initVal.syncPool.RunExecute(ctx, &conntype.ExecArgs{
			Query:         initQuery.Query,
			Args:          nil,
			IsTransaction: false,
		})

		if initErr != nil {
			return errgen.ErrG.NewError(initErr, "self init failed, init query failed")
		}
	}
	p.initVal.initSyncFlag.Store(true)
	return nil
}

func (p *fetchGroupPlanV1) subSyncRun(gIdent string, planState *PlanState, fnName string, fn func(string, *PlanState) error) error {
	doneChan := planState.ctx.Done()
	sharedDoneChan := p.initVal.sharedStateCtx.Done()

	var ret error = nil

	select {
	case <-doneChan:
		ret = errgen.ErrG.NewError(nil, "timeout context, fn:%s", fnName)
	case <-sharedDoneChan:
		ret = errgen.ErrG.NewError(nil, "shared state timeout context, fn:%s", fnName)
	default:

		old := time.Now()
		ret = fn(gIdent, planState)
		p.initVal.metricSet.Assignment(p.name, gIdent+"."+fnName+".epel", float64(time.Now().Sub(old).Milliseconds())/1000.0)
	}

	return ret
}

func (p *fetchGroupPlanV1) subReadRun(
	gIdent string,
	groupReadConn conntype.ConnPool,
	planState *PlanState,
	fnName string,
	fn func(string, conntype.ConnPool, *PlanState) error) error {
	doneChan := planState.ctx.Done()
	sharedDoneChan := p.initVal.sharedStateCtx.Done()

	var ret error = nil

	select {
	case <-doneChan:
		ret = errgen.ErrG.NewError(nil, "timeout context, fn:%s", fnName)
	case <-sharedDoneChan:
		ret = errgen.ErrG.NewError(nil, "shared state timeout context, fn:%s", fnName)
	default:

		old := time.Now()
		ret = fn(gIdent, groupReadConn, planState)

		p.initVal.metricSet.Assignment(
			p.name,
			strings.Join([]string{gIdent, fnName, "epel"}, "."),
			float64(time.Now().Sub(old).Milliseconds())/1000.0)
	}

	return ret
}

func (p *fetchGroupPlanV1) initGroupConn(gIdent string, c conntype.ConnPool, ps *PlanState) error {
	initConf := p.initVal.useConf.FetchGroup.Init
	if initConf == nil || initConf.Read == nil {
		return nil
	}

	if load, exists := p.initVal.initGroupReadFlag.Load(gIdent); exists {
		now := time.Now()
		if now.Sub(load).Seconds() < 60.0 {
			return nil
		}

		p.initVal.initGroupReadFlag.Delete(gIdent)
	}

	for _, val := range initConf.Read {
		data, _, _, err := c.RunQuery(ps.ctx, &conntype.QueryArgs{
			Query:         val.TriggerQuery,
			Args:          nil,
			IsTransaction: false,
		})
		if err != nil {
			return errgen.ErrG.NewError(err, "init read serial connection pool failed, trigger query failed")
		}

		if len(data) <= 0 {
			continue
		}

		err = c.RunExecute(ps.ctx, &conntype.ExecArgs{
			Query:         val.Query,
			Args:          nil,
			IsTransaction: false,
		})
		if err != nil {
			return errgen.ErrG.NewError(err, "init read serial connection pool failed")
		}
	}

	p.initVal.initGroupReadFlag.Store(gIdent, time.Now())
	return nil
}
func (p *fetchGroupPlanV1) makeSchema(group string, ident string) string {
	return strings.Join([]string{group, ident}, "_")
}

func (p *fetchGroupPlanV1) runSubFetchSync(gIdent string, groupReadConn conntype.ConnPool, planState *PlanState) error {
	pConf := p.initVal.useConf.FetchGroup
	commitCnt := 0

	if pConf.Plans.Self.IsTransaction && pConf.Plans.Self.CommitCount != nil {
		commitCnt = *pConf.Plans.Self.CommitCount
	} else {
		commitCnt = 1
	}

	var buf [][]any = nil
	var isInitBuf = false
	var pushCnt = 0

	err := groupReadConn.RunFetch(planState.ctx, &conntype.FetchArgs{
		Query: pConf.Plans.Read.Query,
		Args:  nil,
	}, func(rows []any, name []string, ty []conntype.ConnPoolColType) error {
		if !isInitBuf {
			buf = generic.ZeroTwoArray[any](len(name), commitCnt)
			isInitBuf = true
		}

		copy(buf[pushCnt], rows)
		pushCnt += 1

		if pushCnt < commitCnt {
			return nil
		}

		if execErr := p.initVal.syncPool.RunExecute(planState.ctx, &conntype.ExecArgs{
			Query:         pConf.Plans.Self.Query,
			IsTransaction: pConf.Plans.Self.IsTransaction,
			Args:          buf,
		}); execErr != nil {
			return errgen.ErrG.NewError(execErr, "sync fetch fail, query failed")
		}

		pushCnt = 0
		return nil
	})

	if err != nil {
		return errgen.ErrG.NewError(err, "sync fetch fail %s", gIdent)
	}

	if pushCnt > 0 {
		cutBuf := buf[:pushCnt]
		if execErr := p.initVal.syncPool.RunExecute(planState.ctx, &conntype.ExecArgs{
			Query:         pConf.Plans.Self.Query,
			IsTransaction: pConf.Plans.Self.IsTransaction,
			Args:          cutBuf,
		}); execErr != nil {
			return errgen.ErrG.NewError(execErr, "last exists data insert failed")
		}
	}
	return nil
}

func (p *fetchGroupPlanV1) subConnRun(gIdent string, groupReadConn conntype.ConnPool, planState *PlanState) error {
	if err := p.subReadRun(gIdent, groupReadConn, planState, "init.groupConn", p.initGroupConn); err != nil {
		return err
	}

	old := time.Now()
	if err := p.runSubFetchSync(gIdent, groupReadConn, planState); err != nil {
		return err
	}

	p.initVal.metricSet.Assignment(
		p.name,
		strings.Join([]string{gIdent, "runSubFetchSync", "epel"}, "."),
		float64(time.Now().Sub(old).Milliseconds())/1000.0)

	return nil
}

func (p *fetchGroupPlanV1) connData(connL map[string]conntype.ConnPool, ps *PlanState) error {
	wg := sync.WaitGroup{}
	catchErrCnt := atomic.Int32{}
	totalCnt := atomic.Int32{}

	var doFn func(callback func()) = wg.Go

	pConf := p.initVal.useConf.FetchGroup

	if pConf.IsSerial {
		doFn = func(f func()) {
			f()
		}
	}

	if pConf.Filter != nil {
		fIdents, filterErr := p.getFilterIdents(ps)
		if filterErr != nil {
			return errgen.ErrG.NewError(filterErr, "get failed filter")
		}

		for _, fIdent := range fIdents {
			conn, exists := connL[fIdent]
			if !exists {
				continue
			}

			gIdent := p.makeSchema(pConf.Group, fIdent)
			doFn(func() {
				totalCnt.Add(1)

				if err := p.subConnRun(gIdent, conn, ps); err != nil {
					catchErrCnt.Add(1)
					p.initVal.planLog.Error("%s", err.Error())
					return
				}
			})
		}
	} else {
		for ident, conn := range connL {
			gIdent := p.makeSchema(pConf.Group, ident)
			doFn(func() {
				totalCnt.Add(1)

				if err := p.subConnRun(gIdent, conn, ps); err != nil {
					catchErrCnt.Add(1)
					p.initVal.planLog.Error("%s", err.Error())
					return
				}
			})
		}
	}

	wg.Wait()

	if catchErrCnt.Load() > 0 {
		return errgen.ErrG.NewError(nil, "groupPlan:(name:%s, group:%s), total:%d ,errCnt:%d",
			p.name, pConf.Group, totalCnt.Load(), catchErrCnt.Load())
	}

	p.initVal.metricSet.Assignments(p.name, map[string]float64{
		"totalCnt": float64(totalCnt.Load()),
		"errCnt":   float64(catchErrCnt.Load()),
	})

	return nil
}

func (p *fetchGroupPlanV1) getFilterIdents(planState *PlanState) ([]string, error) {
	pConf := p.initVal.useConf.FetchGroup

	if pConf.Filter == nil {
		return []string{}, nil
	}

	var fp conntype.ConnPool = nil

	if pConf.Filter.IsManager {
		fp = manage.ManageP
	} else {
		if pConf.Filter.Ident == nil {
			return nil, errgen.ErrG.NewError(nil, "group plan ident not setting")
		}
		gp, gpErr := p.initVal.groupState.GetConnPool(*pConf.Filter.Ident)
		if gpErr != nil {
			return nil, errgen.ErrG.NewError(gpErr, "group plan load failed conn")
		}
		fp = gp
	}

	data, col, t, err := fp.RunQuery(planState.ctx, &conntype.QueryArgs{
		Query: pConf.Filter.Query,
		Args:  []any{config.SyncGroup},
	})

	if err != nil {
		return nil, errgen.ErrG.NewError(err, "load failed group filter")
	}

	if len(col) <= 0 {
		return nil, errgen.ErrG.NewError(nil, "group filter query is not exists cols")
	}

	if t[0] != conntype.ConnPoolColTypeText {
		return nil, errgen.ErrG.NewError(nil, "group filter query is not string type")
	}

	if len(data) <= 0 {
		return []string{}, nil
	}

	var idents []string = make([]string, len(data))
	for idx, ident := range data {
		idents[idx] = ident[0].(string)
	}
	return idents, nil
}

func (p *fetchGroupPlanV1) Run(planState *PlanState, isWait bool) error {
	if p.initVal.useConf.Type != string(PlanTypeFetchGroup) && p.initVal.useConf.FetchGroup == nil {
		return errgen.ErrG.NewError(nil, "not setting fetch group config")
	}

	if isWait {
		interval := time.Duration(p.initVal.useConf.FetchGroup.Interval.Sec) * time.Second
		utils.IntervalSleep(interval, time.Millisecond*10)
	}

	if utils.IsConextDone(planState.ctx) {
		p.initVal.planLog.Debug("fetch group plan[%s] - before connData ctx done", p.name)
		return nil
	}

	if err := p.subSyncRun("__no_group__", planState, "init.self", p.initSelf); err != nil {
		return err
	}

	if utils.IsConextDone(planState.ctx) {
		p.initVal.planLog.Debug("fetch group plan[%s] - before GetConnPoolList ctx done", p.name)
		return nil
	}

	connL, connListErr := p.initVal.groupState.GetConnPoolList()
	if connListErr != nil {
		return errgen.ErrG.NewError(connListErr, "get conn pool list, failed")
	}

	if utils.IsConextDone(planState.ctx) {
		p.initVal.planLog.Debug("fetch group plan[%s] - before connData ctx done", p.name)
		return nil
	}

	return p.connData(connL, planState)
}

var _ Plan = (*fetchGroupPlanV1)(nil)
