package plan

import (
	"context"
	"oncecall/utils/generic"
)

type PlanState struct {
	ctx           context.Context
	vmGlobalMap   *generic.SyncMap[string, any]
	paramMap      *generic.SyncMap[int, [][]any]
	groupParamMap *generic.SyncMap[string, *generic.SyncMap[int, [][]any]]
}

func NewPlanState(ctx context.Context) *PlanState {
	return &PlanState{
		ctx: ctx,

		vmGlobalMap:   generic.NewGenericSyncMap[string, any](),
		paramMap:      generic.NewGenericSyncMap[int, [][]any](),
		groupParamMap: generic.NewGenericSyncMap[string, *generic.SyncMap[int, [][]any]](),
	}
}
