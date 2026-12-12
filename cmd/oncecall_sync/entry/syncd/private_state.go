package syncd

import (
	"context"

	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/extension/log"
	"oncecall/extension/metric"
	"oncecall/utils/generic"
)


type PrivateState struct {
	planMap *generic.SyncMap[string, cfg.PlanConfig]
}

func NewPrivateState(ctx context.Context, m metric.MetricExtension, logger log.LoggerLogExtension[any]) *PrivateState {
	return &PrivateState{
		planMap: generic.NewGenericSyncMap[string, cfg.PlanConfig](),
	}
}

func PushPlanMap() {
	
}

func DelPlanMap() {
	
}

func ReadPlanMap() {
	
}