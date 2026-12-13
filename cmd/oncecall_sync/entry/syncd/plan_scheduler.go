package syncd

import (
	"context"
	"oncecall/appctx"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/entry/vo"
	"oncecall/cmd/oncecall_sync/global/log"
	"oncecall/cmd/oncecall_sync/global/metric"
	"oncecall/cmd/oncecall_sync/plan/v1"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/extension/parser"
	"oncecall/msg"
	"oncecall/utils/generic"
	"sync"
	"sync/atomic"
	"unsafe"
)

type planSchedState struct {
	hash      int64
	p         plan.Plan
	isRunning atomic.Bool
	Data      cfg.PlanConfig
}

type PlanScheduler struct {
	planData    *generic.SyncMap[string, *planSchedState]
	sharedGroup state.SharedGroupCtl
	cancelFn    context.CancelFunc
	isRunning   atomic.Bool
	psPool      sync.Pool
}

func NewPlanScheduler(sharedGroup state.SharedGroupCtl) *PlanScheduler {
	return &PlanScheduler{
		planData: generic.NewGenericSyncMap[string, *planSchedState](),
		sharedGroup: sharedGroup,
		cancelFn: nil,
		isRunning: atomic.Bool{},
		psPool: sync.Pool{},
	}
}

func (ps *PlanScheduler) delPlan(_ *appctx.CustomContext, planList []vo.SyncdPlanData) {
	newPlan := make([]string, len(planList))

	newPlanHash := make(map[string]int64, 20)
	for idx, p := range planList {
		newPlan[idx] = p.Name
		newPlanHash[p.Name] = p.Hash
	}

	alive := make([]string, 0, 100)
	ps.planData.Range(func(key string, _ *planSchedState) bool {
		alive = append(alive, key)
		return true
	})

	delPlan := generic.Difference(newPlan, alive)

	for _, delP := range delPlan {
		aliveP, aliveExists := ps.planData.Load(delP)
		if aliveExists && aliveP.hash != newPlanHash[delP] {
			_ = aliveP.p.Close()
			ps.planData.Delete(delP)
		}
	}
}

func (ps *PlanScheduler) newPlan(ctx *appctx.CustomContext, planList []vo.SyncdPlanData) {
	for _, p := range planList {
		if pData, exists := ps.planData.Load(p.Name); exists && pData.hash == p.Hash {
			continue
		}

		output := cfg.PlanConfig{}
		planParser := parser.TomlParserExtension[cfg.PlanConfig]{}

		if err := planParser.Parse(unsafe.Slice(unsafe.StringData(p.Data), len(p.Data)), &output); err != nil {
			ctx.InsertMsg(err, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code:   msg.SYNC___SYNCD_LOAD_FAILED_NEW_PLAN,
			}, appctx.CustomContextLogFormat{
				Fmt:  "load plan failed : (name:%s, type:%s)",
				Args: []any{p.Name, p.Type},
			})
		}

		newPlan, newPlanErr := plan.NewPlan(&output)
		if newPlanErr != nil {
			ctx.InsertMsg(newPlanErr, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code:   msg.SYNC___SYNCD_LOAD_FAILED_NEW_PLAN,
			}, appctx.CustomContextLogFormat{
				Fmt:  "create plan failed : (name:%s, type:%s)",
				Args: []any{p.Name, p.Type},
			})
			continue
		}

		if err := newPlan.Init(p.Name, ps.sharedGroup, metric.Metric, log.Log.Plan, output); err != nil {
			ctx.InsertMsg(err, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code:   msg.SYNC___SYNCD_LOAD_FAILED_NEW_PLAN,
			}, appctx.CustomContextLogFormat{
				Fmt:  "init plan failed : (name:%s, type:%s)",
				Args: []any{p.Name, p.Type},
			})
			continue
		}

		ps.planData.Store(p.Name, &planSchedState{
			hash: p.Hash,
			p:    newPlan,
			Data: output,
		})
	}
}

func (ps *PlanScheduler) SyncAlive(ctx *appctx.CustomContext, planList []vo.SyncdPlanData) {
	ps.delPlan(ctx, planList)
	if ctx.IsErr() {
		return
	}

	ps.newPlan(ctx, planList)
	if ctx.IsErr() {
		return
	}
}

func (ps *PlanScheduler) Run() {
	ctx := ps.sharedGroup.GetContext()

	if !ps.isRunning.Load() {
		return
	}

	psCtx, cancel := context.WithCancel(ctx)
	ps.cancelFn = cancel

	defer cancel()
	defer ps.isRunning.Store(false)
	ps.psPool.New = func() any {
		return plan.NewPlanState(ctx)
	}
	ps.isRunning.Store(true)

	for ps.isRunning.Load() {
		select {
		case <-psCtx.Done():
			ps.isRunning.Store(false)
		default:
			ps.planData.Range(func(key string, p *planSchedState) bool {
				if p.isRunning.Load() {
					return true
				}

				newPs, convOk := ps.psPool.Get().(*plan.PlanState)
				if !convOk {
					panic("invalid pool state")
					return false
				}

				if err := p.p.Run(newPs, true); err != nil {
					dummyCtx := appctx.WithStdContext(ctx)
					dummyCtx.InsertMsg(err, appctx.CustomContextMsg{
						Code:   msg.SYNC___SYNCD_FAILED_PLAN_RUN,
						Target: msg.SYNC_TAGET,
					}, appctx.CustomContextLogFormat{
						Fmt: "plan run failed [%s]",
						Args: []any{key},
					})

					log.Log.Entry.Error("%s", dummyCtx.Err().Error())
				}

				return true
			})
		}
	}
}
