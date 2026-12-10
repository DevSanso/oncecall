package plan

import (
	"io"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/extension/log"
	"oncecall/extension/metric"
)

type PlanType string

const (
	PlanTypeSimple     PlanType = "simple"
	PlanTypeGroup      PlanType = "group"
	PlanTypeFetchGroup PlanType = "fetch_group"
)

type Plan interface {
	Init(string, state.SharedGroupCtlGetter, metric.MetricSetExtension, log.LoggerLogExtension[any], cfg.PlanConfig) error
	Run(planState *PlanState, isWait bool) error
	io.Closer
}
