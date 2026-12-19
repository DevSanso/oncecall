package metric

import "oncecall/extension/metric"

var (
	PoolMetric metric.MetricExtension = &metric.SimpleMetricExtension{}
	PlanMetric metric.MetricExtension = &metric.SimpleMetricExtension{}
)
