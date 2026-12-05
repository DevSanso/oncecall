package metric

type MetricAddExtension interface {
	Add(name, key string, value float64)
	Adds(name string, data map[string]float64)
	Assignment(name, key string, value float64)
	Assignments(name string, data map[string]float64)
}

type MetricDropExtension interface {
	DeleteFromName(name string)
}

type MetricSetExtension interface {
	MetricAddExtension
	MetricDropExtension
}

type MetricExtension interface {
	MetricSetExtension
	Reset()
	Get(name, key string) float64
	Print() string
}
