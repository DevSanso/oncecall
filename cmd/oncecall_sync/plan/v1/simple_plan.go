package plan

import (
	"context"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/connpool/types"
	conntype "oncecall/connpool/types"
	"oncecall/errgen"
	"oncecall/extension/log"
	"oncecall/extension/metric"

	"oncecall/extension/pool"
	"oncecall/utils"
	"oncecall/utils/generic"
	"oncecall/vm"
	"sync"
	"sync/atomic"
	"time"
)

const simplePlanDefaultSchema = "simple_default"

type simplePlanV1 struct {
	name string

	initVal struct {
		metricSet      metric.MetricSetExtension[float64]
		sharedStateCtx context.Context
		initFlag       atomic.Bool
		initReadFlag   atomic.Bool
		initSyncFlag   atomic.Bool
		once           sync.Once
		useConf        cfg.PlanConfig
		sqlFlag        bool
		planLog        log.LoggerLogExtension[any]

		readConnPool []conntype.ConnPool
		//group,ident
		readConnPoolIndexMap map[generic.Pair[string, string]]int

		syncPool conntype.ConnPool
		vmPool   pool.PoolExtension[generic.NoImplCloser[vm.Vm], [][]any]
		cacheSQL sqlCacheMap
	}
}

func (p *simplePlanV1) Close() error {
	p.initVal.metricSet.DeleteFromName(p.name)
	_ = p.initVal.cacheSQL.Close()
	return nil
}

func (p *simplePlanV1) Init(name string, s state.SharedGroupCtlGetter, met metric.MetricExtension[float64], planLog log.LoggerLogExtension[any], pConf cfg.PlanConfig) error {
	if p.initVal.initFlag.Load() {
		return errgen.ErrG.NewError(nil, "already init")
	}
	var err error = nil

	if pConf.Simple == nil {
		return errgen.ErrG.NewCriticalError(nil, "Simple Plan Config is nil")
	}

	conf := pConf.Simple

	p.initVal.once.Do(func() {
		p.initVal.readConnPoolIndexMap = make(map[generic.Pair[string, string]]int, len(conf.Plans.Read))
		p.initVal.metricSet = met
		p.name = name

		cacheSQL, sqlErr := newSQLCacheMap(s.GetContext(), met, planLog)
		if sqlErr != nil {
			err = errgen.ErrG.NewError(sqlErr, "create failed cacheSQL")
			return
		}
		p.initVal.cacheSQL = cacheSQL
		p.initVal.initReadFlag = atomic.Bool{}

		for idx := range conf.Plans.Read {
			ident := conf.Plans.Read[idx].ReadIdent
			group := conf.Plans.Read[idx].ReadGroup
			shared := s.Get(group)
			if shared == nil {
				err = errgen.ErrG.NewError(nil, "not exists group %s", group)
				return
			}

			readP, pErr := shared.GetConnPool(ident)
			if pErr != nil {
				err = errgen.ErrG.NewError(nil, "not find pool %s", ident)
				return
			}

			if conf.Plans.Read[idx].ReadPlan.Bind != nil && conf.Plans.Read[idx].ReadPlan.Bind.SQL != nil {
				p.initVal.sqlFlag = true
			}

			p.initVal.readConnPool = append(p.initVal.readConnPool, readP)
			p.initVal.readConnPoolIndexMap[generic.Pair[string, string]{First: group, Second: ident}] = len(p.initVal.readConnPool) - 1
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

		p.initVal.sharedStateCtx = s.GetContext()
		p.initVal.syncPool = syncP
		p.initVal.useConf = pConf
		p.initVal.initFlag.Store(true)
	})

	return err
}

func (p *simplePlanV1) initSelf(planState *PlanState) error {
	ctx := planState.ctx
	if p.initVal.initSyncFlag.Load() {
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
	p.initVal.initSyncFlag.Store(true)
	return nil
}

func (p *simplePlanV1) initRead(planState *PlanState) error {
	ctx := planState.ctx
	if p.initVal.initReadFlag.Load() {
		return nil
	}

	if p.initVal.useConf.Simple.Init == nil || p.initVal.useConf.Simple.Init.Read == nil {
		return nil
	}

	for k, val := range p.initVal.useConf.Simple.Init.Read {
		if k >= len(p.initVal.useConf.Simple.Plans.Read) {
			return errgen.ErrG.NewError(nil, "not exists read idx %d", k)
		}

		group := p.initVal.useConf.Simple.Plans.Read[k].ReadGroup
		ident := p.initVal.useConf.Simple.Plans.Read[k].ReadIdent
		pIdx, ok := p.initVal.readConnPoolIndexMap[generic.Pair[string, string]{First: group, Second: ident}]

		if !ok {
			return errgen.ErrG.NewError(nil, "not exists db[%s:%s], idx[%d]", group, ident, k)
		}
		initDb := p.initVal.readConnPool[pIdx]
		data, _, _, triggerErr := initDb.RunQuery(ctx, &conntype.QueryArgs{
			Query:         val.TriggerQuery,
			Args:          nil,
			IsTransaction: false,
		})

		if triggerErr != nil {
			return errgen.ErrG.NewError(triggerErr, "init failed, trigger query failed db[%s:%s]", group, ident)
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
				return errgen.ErrG.NewError(initErr, "init failed, init query failed db[%s:%s] idx[%d]", group, ident, idx)
			}
		}
	}
	p.initVal.initReadFlag.Store(true)
	return nil
}

func (p *simplePlanV1) runBind(oldData [][]any, planState *PlanState, qPlan *cfg.BindQueryPlan) ([][]any, error) {
	if qPlan.Bind == nil {
		return nil, nil
	}

	if qPlan.Bind.SQL != nil {
		return p.initVal.cacheSQL.Select(simplePlanDefaultSchema, planState.ctx, qPlan.Bind.SQL.Query, qPlan.Bind.SQL.IsTransaction)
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

func (p *simplePlanV1) readRun(planState *PlanState) error {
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
			if err = p.initVal.cacheSQL.CreateCacheTable(simplePlanDefaultSchema, readIdx, names, colType); err != nil {
				return err
			}

			if err = p.initVal.cacheSQL.InsertPlanData(simplePlanDefaultSchema, readIdx, data); err != nil {
				return err
			}
		}

		planState.paramMap.Store(readIdx, data)
	}

	return err
}

func (p *simplePlanV1) syncRun(planState *PlanState) error {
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
func (p *simplePlanV1) subRun(planState *PlanState, fnName string, fn func(*PlanState) error) error {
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
func (p *simplePlanV1) Run(planState *PlanState, isWait bool) error {
	if p.initVal.useConf.Type != string(PlanTypeSimple) && p.initVal.useConf.Simple == nil {
		return errgen.ErrG.NewCriticalError(nil, "simplePlan(name:%s) not init", p.name)
	}

	if isWait {
		interval := time.Duration(p.initVal.useConf.Simple.Interval.Sec) * time.Second
		utils.IntervalSleep(interval, time.Millisecond*10)
	}

	if utils.IsConextDone(planState.ctx) {
		p.initVal.planLog.Debug("simple plan[%s] - before CreateSchema ctx done", p.name)
		return nil
	}

	if err := p.initVal.cacheSQL.CreateSchema(simplePlanDefaultSchema); err != nil {
		return errgen.ErrG.NewError(err, "create schema failed %s", simplePlanDefaultSchema)
	}

	defer func() {
		planState.paramMap.Clear()
		truncErr := p.initVal.cacheSQL.DropSchema(simplePlanDefaultSchema)
		if truncErr != nil {
			panic(truncErr)
		}
	}()

	if utils.IsConextDone(planState.ctx) {
		p.initVal.planLog.Debug("simple plan[%s] - before init.self ctx done", p.name)
		return nil
	}

	if err := p.subRun(planState, "init.self", p.initSelf); err != nil {
		return err
	}

	if utils.IsConextDone(planState.ctx) {
		p.initVal.planLog.Debug("simple plan[%s] - before init.read ctx done", p.name)
		return nil
	}

	if err := p.subRun(planState, "init.read", p.initRead); err != nil {
		return err
	}

	if utils.IsConextDone(planState.ctx) {
		p.initVal.planLog.Debug("simple plan[%s] - before read ctx done", p.name)
		return nil
	}

	if err := p.subRun(planState, "read", p.readRun); err != nil {
		return err
	}

	if utils.IsConextDone(planState.ctx) {
		p.initVal.planLog.Debug("simple plan[%s] - before sync ctx done", p.name)
		return nil
	}

	if err := p.subRun(planState, "sync", p.syncRun); err != nil {
		return err
	}

	return nil
}

var _ Plan = (*simplePlanV1)(nil)
