package plan

import (
	"context"
	"oncecall/extension/log"
	"oncecall/extension/metric"
	"oncecall/utils/generic"
	"sync/atomic"
)

type PlanState struct {
	ctx context.Context

	isInitSelf atomic.Bool
	isInitRead atomic.Bool

	vmGlobalMap   *generic.SyncMap[string, any]
	paramMap      *generic.SyncMap[int, [][]any]
	groupParamMap *generic.SyncMap[string, *generic.SyncMap[int, [][]any]]
	sqlDB         sqlCacheMap
}

func NewPlanState(ctx context.Context, planMetric metric.MetricExtension, cacheSQLLogger log.LoggerLogExtension[any]) (*PlanState, error) {
	cacheSQL, sqlErr := newSQLCacheMap(ctx, planMetric, cacheSQLLogger)
	if sqlErr != nil {
		return nil, sqlErr
	}

	return &PlanState{
		ctx:           ctx,
		isInitRead:    atomic.Bool{},
		isInitSelf:    atomic.Bool{},
		vmGlobalMap:   generic.NewGenericSyncMap[string, any](),
		paramMap:      generic.NewGenericSyncMap[int, [][]any](),
		groupParamMap: generic.NewGenericSyncMap[string, *generic.SyncMap[int, [][]any]](),
		sqlDB:         cacheSQL,
	}, nil
}
