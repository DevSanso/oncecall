package metric

type MetricAddExtension[T any] interface {
	Assignment(name, key string, value T)
	Assignments(name string, data map[string]T)
}

type MetricDropExtension interface {
	DeleteFromName(name string)
}

type MetricSetExtension[T any] interface {
	MetricAddExtension[T]
	MetricDropExtension
}

type MetricExtension[T any] interface {
	MetricSetExtension[T]
	Reset()
	Get(name, key string) (T, bool)
	Print() string
}
