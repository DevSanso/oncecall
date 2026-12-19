package plan

import (
	"io"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/errgen"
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
	Init(string, state.SharedGroupCtlGetter, metric.MetricExtension[float64], log.LoggerLogExtension[any], cfg.PlanConfig) error
	Run(planState *PlanState, isWait bool) error
	io.Closer
}

func NewPlan(conf *cfg.PlanConfig) (Plan, error) {
	switch PlanType(conf.Type) {
	case PlanTypeSimple:
		return &simplePlanV1{}, nil
	case PlanTypeGroup:
		return &groupPlanV1{}, nil
	case PlanTypeFetchGroup:
		return &fetchGroupPlanV1{}, nil
	}

	return nil, errgen.ErrG.NewError(nil, "not support plan :%s", conf.Type)
}
