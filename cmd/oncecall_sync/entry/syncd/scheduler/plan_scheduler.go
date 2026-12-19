package scheduler

import (
	"context"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/entry/vo"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/errgen"
	"oncecall/extension/log"
	"oncecall/extension/metric"
	"oncecall/extension/parser"
	"oncecall/utils/generic"
	"sync/atomic"

	"unsafe"
)

type PlanScheduler struct {
	sharedGroup state.SharedGroupCtl
	cancelFn    context.CancelFunc
	planRoutine *generic.SyncMap[string, *planSchedGoroutine]
	isClose     atomic.Bool
	planLog     log.LoggerLogExtension[any]
	planMet     metric.MetricExtension[float64]
}

func NewPlanScheduler(sharedGroup state.SharedGroupCtl, planLog log.LoggerLogExtension[any], planMetric metric.MetricExtension[float64]) *PlanScheduler {
	return &PlanScheduler{
		sharedGroup: sharedGroup,
		cancelFn:    nil,
		planRoutine: generic.NewGenericSyncMap[string, *planSchedGoroutine](),
		planLog:     planLog,
		planMet:     planMetric,
	}
}

func (ps *PlanScheduler) delPlan(planList []vo.SyncdPlanData) {
	newPlan := make([]string, len(planList))

	newPlanHash := make(map[string]int64, 20)
	for idx, p := range planList {
		newPlan[idx] = p.Name
		newPlanHash[p.Name] = p.Hash
	}

	alive := make([]string, 0, 100)
	ps.planRoutine.Range(func(key string, psg *planSchedGoroutine) bool {
		alive = append(alive, key)
		return true
	})

	delPlan := generic.Difference(newPlan, alive)

	for _, delP := range delPlan {
		aliveP, aliveExists := ps.planRoutine.Load(delP)
		newHash, hashExists := newPlanHash[delP]

		if aliveExists && (!hashExists || aliveP.Hash() != newHash) {
			_ = aliveP.Close()
			ps.planRoutine.Delete(delP)
		}
	}
}

func (ps *PlanScheduler) newPlan(planList []vo.SyncdPlanData) error {
	errCatchPlanName := make([]string, 0)

	for _, p := range planList {
		if pData, exists := ps.planRoutine.Load(p.Name); exists && pData.Hash() == p.Hash {
			continue
		}

		if p.Data == "" {
			return errgen.ErrG.NewError(nil, "load plan failed, empty data : (name:%s, type:%s)", p.Name, p.Type)
		}

		output := cfg.PlanConfig{}
		planParser := parser.TomlParserExtension[cfg.PlanConfig]{}

		if err := planParser.Parse(unsafe.Slice(unsafe.StringData(p.Data), len(p.Data)), &output); err != nil {
			return errgen.ErrG.NewError(err, "load plan failed : (name:%s, type:%s)", p.Name, p.Type)
		}

		goroutine := newPlanSchedGoroutine(ps.planLog, ps.planMet, p.Hash, ps.sharedGroup, p.Name, output)
		if err := goroutine.Run(); err != nil {
			ps.planLog.Error("%s", errgen.ErrG.NewError(err, "run plan failed : (name:%s, type:%s)", p.Name, p.Type))
			errCatchPlanName = append(errCatchPlanName, p.Name)
		}
		ps.planRoutine.Store(p.Name, goroutine)
	}

	if len(errCatchPlanName) > 0 {
		return errgen.ErrG.NewError(nil, "newPlan error : cnt:[all:%d, fail:%d], err_list: %v", len(planList), len(errCatchPlanName), errCatchPlanName)
	}

	return nil
}

func (ps *PlanScheduler) DisPatch(planList []vo.SyncdPlanData) error {
	if ps.isClose.Load() {
		return nil
	}

	if err := ps.newPlan(planList); err != nil {
		return errgen.ErrG.NewError(err, "new plan failed")
	}

	if ps.isClose.Load() {
		return nil
	}

	ps.delPlan(planList)

	return nil
}

func (ps *PlanScheduler) Close() error {
	if !ps.isClose.CompareAndSwap(false, true) {
		return nil
	}

	ps.planRoutine.Range(func(key string, value *planSchedGoroutine) bool {
		_ = value.Close()
		ps.planRoutine.Delete(key)
		return true
	})

	return nil
}
