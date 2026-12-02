package plan

import (
	"context"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/connpool/types"
	conntype "oncecall/connpool/types"
	"oncecall/errgen"

	"oncecall/extension/pool"
	"oncecall/utils"
	"oncecall/utils/generic"
	"oncecall/vm"
	"sync"
	"sync/atomic"
	"time"
)

type SimplePlanV1 struct {
	name string

	initVal struct {
		sharedStateCtx context.Context
		initFlag       atomic.Bool
		once           sync.Once
		useConf        cfg.PlanConfig
		sqlFlag        bool

		readConnPool         []conntype.ConnPool
		readConnPoolIndexMap map[string]int

		syncPool conntype.ConnPool
		vmPool   pool.PoolExtension[generic.NoImplCloser[vm.Vm], [][]any]
	}
}

func (p *SimplePlanV1) Close() error {
	return nil
}

func (p *SimplePlanV1) Init(s state.SharedStatePlanCtl, pConf cfg.PlanConfig) error {
	if p.initVal.initFlag.Load() {
		return errgen.ErrG.NewError(nil, "already init")
	}
	var err error = nil

	if pConf.Simple == nil {
		return errgen.ErrG.NewError(nil, "Simple Plan Config is nil")
	}

	conf := pConf.Simple

	p.initVal.once.Do(func() {
		for idx := range conf.Plans.Read {
			ident := conf.Plans.Read[idx].ReadIdent
			readP, pErr := s.GetConnPool(ident)
			if pErr != nil {
				err = errgen.ErrG.NewError(nil, "not find pool %s", ident)
				return
			}

			if conf.Plans.Read[idx].ReadPlan.Bind != nil && conf.Plans.Read[idx].ReadPlan.Bind.SQL != nil {
				p.initVal.sqlFlag = true
			}

			p.initVal.readConnPool = append(p.initVal.readConnPool, readP)
			p.initVal.readConnPoolIndexMap[ident] = len(p.initVal.readConnPool) - 1
		}
		syncP, syncErr := s.GetConnPool(config.SyncIdent)
		if syncErr != nil {
			err = errgen.ErrG.NewError(nil, "not find pool %s", syncErr)
			return
		}
		p.initVal.sharedStateCtx = s.GetContext()
		p.initVal.syncPool = syncP
		p.initVal.useConf = pConf
		p.initVal.initFlag.Store(true)
	})

	return err
}

func (p *SimplePlanV1) initSelf(planState *PlanState) error {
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

func (p *SimplePlanV1) initOther(planState *PlanState) error {
	ctx := planState.ctx
	if planState.isInitOther.Load() {
		return nil
	}

	if p.initVal.useConf.Simple.Init == nil || p.initVal.useConf.Simple.Init.Other == nil {
		return nil
	}

	for k, val := range p.initVal.useConf.Simple.Init.Other {
		pIdx, ok := p.initVal.readConnPoolIndexMap[k]
		if !ok {
			return errgen.ErrG.NewError(nil, "not exists %s", k)
		}
		initDb := p.initVal.readConnPool[pIdx]
		data, _, _, triggerErr := initDb.RunQuery(ctx, &conntype.QueryArgs{
			Query:         val.TriggerQuery,
			Args:          nil,
			IsTransaction: false,
		})

		if triggerErr != nil {
			return errgen.ErrG.NewError(triggerErr, "init failed, trigger query failed db[%s]", k)
		}

		if len(data) <= 0 {
			continue
		}

		for idx := range val.Query {
			initErr := initDb.RunExecute(ctx, &conntype.ExecArgs{
				Query:         val.Query[idx],
				Args:          nil,
				IsTransaction: false,
			})

			if initErr != nil {
				return errgen.ErrG.NewError(initErr, "init failed, init query failed db[%s] idx[%d]", k, idx)
			}
		}
	}

	return nil
}

func (p *SimplePlanV1) runBind(oldData [][]any, planState *PlanState, qPlan *cfg.ScriptQueryPlan) ([][]any, error) {
	if qPlan.Bind == nil {
		return nil, nil
	}

	if qPlan.Bind.SQL != nil {
		return planState.sqlDB.Select(planState.ctx, qPlan.Bind.SQL.Query, qPlan.Bind.SQL.IsTransaction)
	} else if qPlan.Bind.Vm != nil {
		vmData, vmErr := p.initVal.vmPool.Use(func(data generic.NoImplCloser[vm.Vm]) ([][]any, error) {
			return data.Val.Do(planState.vmGlobalMap, qPlan.Bind.Vm.Script, planState.paramMap)
		})
		return vmData, vmErr
	} else if qPlan.Bind.Prev {
		return oldData, nil
	}

	return nil, nil
}

func (p *SimplePlanV1) readRun(planState *PlanState) error {
	var data [][]any = nil
	var names []string = nil
	var colType []types.ConnPoolColType = nil
	var err error = nil

	if p.initVal.useConf.Simple.Plans.Read == nil {
		return nil
	}

	for readIdx, readPlan := range p.initVal.useConf.Simple.Plans.Read {

		readP := p.initVal.readConnPool[readIdx]

		if readPlan.ReadPlan.Bind == nil {
			data, names, colType, err = readP.RunQuery(planState.ctx, &types.QueryArgs{
				Query:         readPlan.ReadPlan.Query,
				Args:          nil,
				IsTransaction: readPlan.ReadPlan.Tran,
			})
		} else {
			var useData [][]any
			var useErr error

			useData, useErr = p.runBind(data, planState, &readPlan.ReadPlan)

			if useErr != nil {
				return useErr
			}

			data, names, colType, err = readP.RunQuery(planState.ctx, &types.QueryArgs{
				Query:         readPlan.ReadPlan.Query,
				Args:          useData[0],
				IsTransaction: readPlan.ReadPlan.Tran,
			})
		}

		if err != nil {
			return err
		}

		if p.initVal.sqlFlag {
			if err = planState.sqlDB.CreateCacheTable(readIdx, names, colType); err != nil {
				return err
			}

			if err = planState.sqlDB.InsertPlanData(readIdx, data); err != nil {
				return err
			}
		}

		planState.paramMap.Store(readIdx, data)
	}

	return err
}

func (p *SimplePlanV1) syncRun(planState *PlanState) error {
	data, err := p.runBind(nil, planState, &p.initVal.useConf.Simple.Plans.Sync)
	if err != nil {
		return err
	}

	return p.initVal.syncPool.RunExecute(planState.ctx, &conntype.ExecArgs{
		Query:         p.initVal.useConf.Simple.Plans.Sync.Query,
		Args:          data,
		IsTransaction: p.initVal.useConf.Simple.Plans.Sync.Tran,
	})
}
func (p *SimplePlanV1) subRun(planState *PlanState, fnName string, fn func(*PlanState) error) error {
	doneChan := planState.ctx.Done()
	sharedDoneChan := p.initVal.sharedStateCtx.Done()

	var ret error = nil

	select {
	case <-doneChan:
		ret = errgen.ErrG.NewError(nil, "timeout context, fn:%s", fnName)
	case <-sharedDoneChan:
		ret = errgen.ErrG.NewError(nil, "shared state timeout context, fn:%s", fnName)
	default:
		ret = fn(planState)
	}

	return ret
}
func (p *SimplePlanV1) Run(planState *PlanState, isWait bool) error {
	if isWait {
		interval := time.Duration(p.initVal.useConf.Simple.Interval.Sec) * time.Second
		utils.IntervalSleep(interval, time.Millisecond*10)
	}
	defer planState.paramMap.Clear()

	if err := p.subRun(planState, "init.self", p.initSelf); err != nil {
		return errgen.ErrG.NewError(err, "")
	}

	if err := p.subRun(planState, "init.other", p.initOther); err != nil {
		return errgen.ErrG.NewError(err, "")
	}

	if err := p.subRun(planState, "init.read", p.readRun); err != nil {
		return errgen.ErrG.NewError(err, "")
	}

	if err := p.subRun(planState, "init.sync", p.syncRun); err != nil {
		return errgen.ErrG.NewError(err, "")
	}

	return nil
}

var _ Plan = (*SimplePlanV1)(nil)
