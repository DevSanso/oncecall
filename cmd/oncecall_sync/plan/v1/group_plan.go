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
	"strings"

	"oncecall/extension/pool"
	"oncecall/utils"
	"oncecall/utils/generic"
	"oncecall/vm"
	"sync"
	"sync/atomic"
	"time"
)

type groupPlanV1 struct {
	name string

	initVal struct {
		sharedStateCtx    context.Context
		metricSet         metric.MetricSetExtension[float64]
		planLog           log.LoggerLogExtension[any]
		initFlag          atomic.Bool
		initGroupReadFlag *generic.SyncMap[string, time.Time]
		initSyncFlag      atomic.Bool
		once              sync.Once
		useConf           cfg.PlanConfig
		sqlFlag           bool

		syncPool conntype.ConnPool
		cacheSQL sqlCacheMap
		vmPool   pool.PoolExtension[generic.NoImplCloser[vm.Vm], [][]any]

		groupState state.SharedState
	}
}

func (p *groupPlanV1) Close() error {
	p.initVal.metricSet.DeleteFromName(p.name)
	_ = p.initVal.cacheSQL.Close()
	return nil
}

func (p *groupPlanV1) Init(name string, s state.SharedGroupCtlGetter, met metric.MetricExtension[float64], planLog log.LoggerLogExtension[any], pConf cfg.PlanConfig) error {
	if p.initVal.initFlag.Load() {
		return errgen.ErrG.NewError(nil, "already init")
	}
	var err error = nil

	if pConf.Group == nil {
		return errgen.ErrG.NewError(nil, "Group Plan Config is nil")
	}

	conf := pConf.Group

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
		p.initVal.initGroupReadFlag = generic.NewGenericSyncMap[string, time.Time]()

		for idx := range conf.Plans.Read {
			if conf.Plans.Read[idx].ReadPlan.Bind == nil {
				continue
			}

			if conf.Plans.Read[idx].ReadPlan.Bind.SQL != nil {
				p.initVal.sqlFlag = true
				break
			}
		}

		if conf.Plans.Sync.Bind != nil && conf.Plans.Sync.Bind.SQL != nil {
			p.initVal.sqlFlag = true
		}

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

		p.initVal.sharedStateCtx = s.GetContext()
		p.initVal.syncPool = syncP
		p.initVal.useConf = pConf
		p.initVal.initFlag.Store(true)
	})

	return err
}

func (p *groupPlanV1) initSelf(_ string, planState *PlanState) error {
	ctx := planState.ctx
	if p.initVal.initSyncFlag.Load() {
		return nil
	}

	if p.initVal.useConf.Group.Init == nil || p.initVal.useConf.Group.Init.Self == nil {
		return nil
	}

	for _, initQuery := range p.initVal.useConf.Group.Init.Self {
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
	p.initVal.initFlag.Store(true)
	return nil
}

func (p *groupPlanV1) subSyncRun(gIdent string, planState *PlanState, fnName string, fn func(string, *PlanState) error) error {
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

func (p *groupPlanV1) subReadRun(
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

func (p *groupPlanV1) initGroupConn(gIdent string, c conntype.ConnPool, ps *PlanState) error {
	conf := p.initVal.useConf.Group

	if load, exists := p.initVal.initGroupReadFlag.Load(gIdent); exists {
		now := time.Now()
		if now.Sub(load).Seconds() < 60.0 {
			return nil
		}

		p.initVal.initGroupReadFlag.Delete(gIdent)
	}

	for _, val := range conf.Init.Group {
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
func (p *groupPlanV1) makeSchema(group string, ident string) string {
	return strings.Join([]string{group, ident}, "_")
}
func (p *groupPlanV1) runBind(schema string, oldData [][]any, planState *PlanState, qPlan *cfg.BindQueryPlan) ([][]any, error) {
	if qPlan.Bind == nil {
		return nil, nil
	}

	if qPlan.Bind.SQL != nil {
		return p.initVal.cacheSQL.Select(schema, planState.ctx, qPlan.Bind.SQL.Query, qPlan.Bind.SQL.IsTransaction)
	} else if qPlan.Bind.Vm != nil {
		pMap, exists := planState.groupParamMap.Load(schema)
		if !exists {
			p.initVal.planLog.Debug("ParamMap not exists %s", schema)
		}
		vmData, vmErr := p.initVal.vmPool.Use(func(data generic.NoImplCloser[vm.Vm]) ([][]any, error) {
			return data.Val.Do(planState.vmGlobalMap, qPlan.Bind.Vm.Script, pMap)
		})
		return vmData, vmErr
	} else if qPlan.Bind.Prev {
		return oldData, nil
	}

	return nil, nil
}

func (p *groupPlanV1) readSubGroupRun(gIdent string, groupReadConn conntype.ConnPool, planState *PlanState) error {
	var data [][]any = nil
	var names []string = nil
	var colType []conntype.ConnPoolColType = nil
	var err error = nil
	var conf = p.initVal.useConf.Group

	if conf.Plans.Read == nil {
		return nil
	}

	for readIdx, readPlan := range conf.Plans.Read {
		if readPlan.ReadPlan.Bind == nil {
			data, names, colType, err = groupReadConn.RunQuery(planState.ctx, &conntype.QueryArgs{
				Query:         readPlan.ReadPlan.Query,
				Args:          nil,
				IsTransaction: readPlan.ReadPlan.Tran,
			})
		} else {
			var useData [][]any
			var useErr error

			useData, useErr = p.runBind(gIdent, data, planState, &readPlan.ReadPlan)

			if useErr != nil {
				return useErr
			}

			data, names, colType, err = groupReadConn.RunQuery(planState.ctx, &conntype.QueryArgs{
				Query:         readPlan.ReadPlan.Query,
				Args:          useData[0],
				IsTransaction: readPlan.ReadPlan.Tran,
			})
		}

		if err != nil {
			return err
		}

		if p.initVal.sqlFlag {

			if err = p.initVal.cacheSQL.CreateCacheTable(gIdent, readIdx, names, colType); err != nil {
				return err
			}

			if err = p.initVal.cacheSQL.InsertPlanData(gIdent, readIdx, data); err != nil {
				return err
			}
		}
		if pMap, exists := planState.groupParamMap.Load(gIdent); exists {
			pMap.Store(readIdx, data)
		} else {
			pMap = generic.NewGenericSyncMap[int, [][]any]()
			pMap.Store(readIdx, data)
			planState.groupParamMap.Store(gIdent, pMap)
		}
	}

	return err
}

func (p *groupPlanV1) runSubSync(gIdent string, planState *PlanState) error {
	data, err := p.runBind(gIdent, nil, planState, &p.initVal.useConf.Group.Plans.Sync)
	if err != nil {
		return err
	}

	return p.initVal.syncPool.RunExecute(planState.ctx, &conntype.ExecArgs{
		Query:         p.initVal.useConf.Group.Plans.Sync.Query,
		Args:          data,
		IsTransaction: p.initVal.useConf.Group.Plans.Sync.Tran,
	})
}

func (p *groupPlanV1) subConnRun(gIdent string, groupReadConn conntype.ConnPool, planState *PlanState) error {
	if err := p.initVal.cacheSQL.CreateSchema(gIdent); err != nil {
		return errgen.ErrG.NewError(err, "create schema failed %s", gIdent)
	}

	defer func() {
		if pMap, exists := planState.groupParamMap.Load(gIdent); exists {
			pMap.Clear()
		}

		if err := p.initVal.cacheSQL.DropSchema(gIdent); err != nil {
			panic(err)
		}

	}()

	if err := p.subReadRun(gIdent, groupReadConn, planState, "init.groupConn", p.initGroupConn); err != nil {
		return err
	}

	if err := p.subReadRun(gIdent, groupReadConn, planState, "read.groupConn", p.readSubGroupRun); err != nil {
		return err
	}

	if err := p.subSyncRun(gIdent, planState, "sync.self", p.runSubSync); err != nil {
		return err
	}

	return nil
}

func (p *groupPlanV1) connData(connL map[string]conntype.ConnPool, ps *PlanState) error {
	wg := sync.WaitGroup{}
	catchErrCnt := atomic.Int32{}
	totalCnt := atomic.Int32{}

	var doFn func(callback func()) = wg.Go

	if p.initVal.useConf.Group.IsSerial {
		doFn = func(f func()) {
			f()
		}
	}

	if p.initVal.useConf.Group.Filter != nil {
		fIdents, filterErr := p.getFilterIdents(ps)
		if filterErr != nil {
			return errgen.ErrG.NewError(filterErr, "get failed filter")
		}

		for _, fIdent := range fIdents {
			conn, exists := connL[fIdent]
			if !exists {
				continue
			}

			gIdent := p.makeSchema(p.initVal.useConf.Group.Group, fIdent)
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
			gIdent := p.makeSchema(p.initVal.useConf.Group.Group, ident)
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
			p.name, p.initVal.useConf.Group.Group, totalCnt.Load(), catchErrCnt.Load())
	}

	p.initVal.metricSet.Assignments(p.name, map[string]float64{
		"totalCnt": float64(totalCnt.Load()),
		"errCnt":   float64(catchErrCnt.Load()),
	})

	return nil
}

func (p *groupPlanV1) getFilterIdents(planState *PlanState) ([]string, error) {
	if p.initVal.useConf.Group.Filter == nil {
		return []string{}, nil
	}

	var fp conntype.ConnPool = nil

	if p.initVal.useConf.Group.Filter.IsManager {
		fp = manage.ManageP
	} else {
		if p.initVal.useConf.Group.Filter.Ident == nil {
			return nil, errgen.ErrG.NewError(nil, "group plan ident not setting")
		}
		gp, gpErr := p.initVal.groupState.GetConnPool(*p.initVal.useConf.Group.Filter.Ident)
		if gpErr != nil {
			return nil, errgen.ErrG.NewError(gpErr, "group plan load failed conn")
		}
		fp = gp
	}

	data, col, t, err := fp.RunQuery(planState.ctx, &conntype.QueryArgs{
		Query: p.initVal.useConf.Group.Filter.Query,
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

func (p *groupPlanV1) Run(planState *PlanState, isWait bool) error {
	if p.initVal.useConf.Type != string(PlanTypeGroup) && p.initVal.useConf.Group == nil {
		return errgen.ErrG.NewError(nil, "not setting group config")
	}

	if isWait {
		interval := time.Duration(p.initVal.useConf.Group.Interval.Sec) * time.Second
		utils.IntervalSleep(interval, time.Millisecond*10)
	}

	if utils.IsConextDone(planState.ctx) {
		p.initVal.planLog.Debug("group plan[%s] - before init.self ctx done", p.name)
		return nil
	}

	if err := p.subSyncRun("__no_group__", planState, "init.self", p.initSelf); err != nil {
		return err
	}

	if utils.IsConextDone(planState.ctx) {
		p.initVal.planLog.Debug("group plan[%s] - before GenConnPoolList ctx done", p.name)
		return nil
	}

	connL, connListErr := p.initVal.groupState.GetConnPoolList()
	if connListErr != nil {
		return errgen.ErrG.NewError(connListErr, "get conn pool list, failed")
	}

	if utils.IsConextDone(planState.ctx) {
		p.initVal.planLog.Debug("group plan[%s] - before connData ctx done", p.name)
		return nil
	}

	return p.connData(connL, planState)
}

var _ Plan = (*groupPlanV1)(nil)
