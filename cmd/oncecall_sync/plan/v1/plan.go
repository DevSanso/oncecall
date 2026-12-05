package plan

import (
	"io"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/extension/metric"
)

type Plan interface {
	Init(state.SharedGroupCtlGetter, metric.MetricSetExtension, cfg.PlanConfig) error
	Run(planState *PlanState, isWait bool) error
	io.Closer
}
