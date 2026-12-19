package metric

import (
	"encoding/json/v2"
	"maps"
	"sync"
)

type SimpleMetricExtension[T any] struct {
	m  map[string]map[string]T
	rw sync.RWMutex
}

func (s *SimpleMetricExtension[T]) Get(name, key string) (T, bool) {
	s.rw.RLock()
	defer s.rw.RUnlock()

	if s.m == nil {
		var temp T
		return temp, false
	}

	return s.m[name][key], true
}

func (s *SimpleMetricExtension[T]) DeleteFromName(name string) {
	s.rw.Lock()
	defer s.rw.Unlock()

	subMap, ok := s.m[name]
	if !ok {
		return
	}

	for k := range maps.Keys(subMap) {
		delete(subMap, k)
	}

	delete(s.m, name)
}

// Reset implements MetricExtension.
func (s *SimpleMetricExtension[T]) Reset() {
	s.rw.Lock()
	defer s.rw.Unlock()

	for k := range s.m {
		subMap := s.m[k]
		for k := range maps.Keys(subMap) {
			delete(subMap, k)
		}
		delete(s.m, k)
	}

	s.m = nil
}

func (s *SimpleMetricExtension[T]) Assignments(name string, data map[string]T) {
	s.rw.Lock()
	defer s.rw.Unlock()

	if s.m == nil {
		s.m = make(map[string]map[string]T, 10)
	}

	if _, ok := s.m[name]; !ok {
		s.m[name] = make(map[string]T, 5)
	}

	maps.Copy(s.m[name], data)
}

func (s *SimpleMetricExtension[T]) Assignment(name, key string, value T) {
	s.rw.Lock()
	defer s.rw.Unlock()

	if s.m == nil {
		s.m = make(map[string]map[string]T, 10)
	}

	if _, ok := s.m[name]; !ok {
		s.m[name] = make(map[string]T, 5)

	}

	s.m[name][key] = value
}

func (s *SimpleMetricExtension[T]) Print() string {
	s.rw.RLock()
	defer s.rw.RUnlock()

	if s.m == nil {
		return "{}"
	}

	metricMsg, marshalErr := json.Marshal(s.m)
	if marshalErr != nil {
		panic(marshalErr)
	}

	return string(metricMsg)
}

var _ MetricExtension[int] = (*SimpleMetricExtension[int])(nil)
