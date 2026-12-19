package metric

import (
	conntype "oncecall/connpool/types"
	"oncecall/extension/metric"
)

var (
	PoolMetric    metric.MetricExtension[float64]                = &metric.TTLMetricExtension[float64]{}
	PoolCmdMetric metric.MetricExtension[conntype.CmdMetricData] = &metric.TTLMetricExtension[conntype.CmdMetricData]{}
	PlanMetric    metric.MetricExtension[float64]                = &metric.SimpleMetricExtension[float64]{}
)
