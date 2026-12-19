package scheduler

import (
	"context"
	"oncecall/appctx"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/plan/v1"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/errgen"
	"oncecall/extension/log"
	"oncecall/extension/metric"
	"oncecall/msg"
	"sync/atomic"
)

type planSchedGoroutine struct {
	hash            int64
	gState          state.SharedGroupCtlGetter
	isRunning       atomic.Bool
	cancel          context.CancelFunc
	planName        string
	data            cfg.PlanConfig
	goroutineMetric metric.MetricExtension[float64]
	goroutineLogger log.LoggerLogExtension[any]
}

func newPlanSchedGoroutine(logger log.LoggerLogExtension[any], met metric.MetricExtension[float64], hash int64, gState state.SharedGroupCtlGetter, planName string, data cfg.PlanConfig) *planSchedGoroutine {
	return &planSchedGoroutine{
		gState:          gState,
		isRunning:       atomic.Bool{},
		hash:            hash,
		planName:        planName,
		data:            data,
		goroutineMetric: met,
		goroutineLogger: logger,
	}
}

func (psg *planSchedGoroutine) Close() error {
	psg.cancel()
	return nil
}

func (psg *planSchedGoroutine) Hash() int64 {
	return psg.hash
}

func (psg *planSchedGoroutine) Run() error {
	if !psg.isRunning.CompareAndSwap(false, true) {
		return errgen.ErrG.NewError(nil, "already running")
	}

	runPlan, planErr := plan.NewPlan(&psg.data)
	if planErr != nil {
		psg.isRunning.Store(false)
		return errgen.ErrG.NewError(planErr, "create plan failed")
	}

	goroutineCtx, cancel := context.WithCancel(psg.gState.GetContext())
	psg.cancel = cancel

	planState := plan.NewPlanState(goroutineCtx)
	if err := runPlan.Init(psg.planName, psg.gState, psg.goroutineMetric, psg.goroutineLogger, psg.data); err != nil {
		cancel()
		_ = runPlan.Close()
		psg.isRunning.Store(false)
		return errgen.ErrG.NewError(err, "plan init failed")
	}

	go func() {
		defer psg.cancel()
		defer psg.isRunning.Store(false)
		defer runPlan.Close()

		loopCond := true
		ctxDownCh := goroutineCtx.Done()
		var ret error = nil
		for loopCond {
			select {
			case <-ctxDownCh:
				loopCond = false
			default:
				ret = runPlan.Run(planState, true)
				if ret != nil {
					select {
					case <-ctxDownCh:
						psg.goroutineLogger.Info("stop plan : %s", psg.planName)
						// context stop after
					default:
						ret = errgen.ErrG.NewError(ret, "plan run failed")
					}
					loopCond = false
				}
			}
		}

		if ret != nil {
			errCtx := appctx.WithStdContext(context.Background())
			errCtx.InsertMsg(ret, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code:   msg.SYNC___SYNCD_FAILED_PLAN_RUN,
			}, appctx.CustomContextLogFormat{
				Fmt:  "plan run failed %s",
				Args: []any{psg.planName},
			})
			psg.goroutineLogger.Error("%s", errCtx.Err().Error())

		}
	}()

	return nil
}

func (psg *planSchedGoroutine) IsRunning() bool {
	return psg.isRunning.Load()
}
