package plan

import (
	"context"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/global/config"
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

type GroupPlanV1 struct {
	name string

	initVal struct {
		sharedStateCtx context.Context
		metricSet      metric.MetricSetExtension
		planLog        log.LoggerLogExtension[any]
		initFlag       atomic.Bool
		once           sync.Once
		useConf        cfg.PlanConfig
		sqlFlag        bool

		syncPool conntype.ConnPool
		vmPool   pool.PoolExtension[generic.NoImplCloser[vm.Vm], [][]any]

		groupState state.SharedState
	}
}

func (p *GroupPlanV1) Close() error {
	p.initVal.metricSet.DeleteFromName(p.name)
	return nil
}

func (p *GroupPlanV1) Init(s state.SharedGroupCtlGetter, met metric.MetricSetExtension, pConf cfg.PlanConfig) error {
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

func (p *GroupPlanV1) initSelf(planState *PlanState) error {
	ctx := planState.ctx
	if planState.isInitSelf.Load() {
		return nil
	}

	if p.initVal.useConf.Simple.Init == nil || p.initVal.useConf.Simple.Init.Self == nil {
		return nil
	}

	for _, initQuery := range p.initVal.useConf.Simple.Init.Self {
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
	return nil
}

func (p *GroupPlanV1) subSyncRun(planState *PlanState, fnName string, fn func(*PlanState) error) error {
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
		ret = fn(planState)
		p.initVal.metricSet.Assignment(p.name, fnName+".epel", float64(time.Now().Sub(old).Milliseconds())/1000.0)
	}

	return ret
}

func (p *GroupPlanV1) subReadRun(
	ident string,
	groupReadConn conntype.ConnPool,
	planState *PlanState,
	fnName string,
	fn func(conntype.ConnPool, *PlanState) error) error {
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
		ret = fn(groupReadConn, planState)

		p.initVal.metricSet.Assignment(
			p.name,
			strings.Join([]string{p.initVal.useConf.Group.Group, ident, fnName, "epel"}, "."),
			float64(time.Now().Sub(old).Milliseconds())/1000.0)
	}

	return ret
}

func (p *GroupPlanV1) initGroupConn(c conntype.ConnPool, ps *PlanState) error {
	conf := p.initVal.useConf.Group

	for _, val := range conf.Init.Group {
		data, _, _, err := c.RunQuery(ps.ctx, &conntype.QueryArgs{
			Query:         val.Query,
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

	return nil
}

func (p *GroupPlanV1) subConnRun(ident string, groupReadConn conntype.ConnPool, planState *PlanState) error {
	if err := p.subReadRun(ident, groupReadConn, planState, "init.groupConn", p.initGroupConn); err != nil {
		return err
	}

	return nil
}

func (p *GroupPlanV1) Run(planState *PlanState, isWait bool) error {
	if isWait {
		interval := time.Duration(p.initVal.useConf.Simple.Interval.Sec) * time.Second
		utils.IntervalSleep(interval, time.Millisecond*10)
	}

	defer func() {

	}()

	if err := p.subSyncRun(planState, "init.self", p.initSelf); err != nil {
		return err
	}

	_, connListErr := p.initVal.groupState.GetConnPoolList()
	if connListErr != nil {
		return errgen.ErrG.NewError(connListErr, "get conn pool list, failed")
	}

	return nil
}

var _ Plan = (*GroupPlanV1)(nil)
