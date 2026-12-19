package metric

import (
	"encoding/json/v2"
	"maps"
	"sync"
	"time"
)

const defaultMetricTTL = 5 * time.Minute

type TTLMetricExtension[T any] struct {
	m       map[string]map[string]T
	expires map[string]map[string]time.Time
	rw      sync.RWMutex
	TTL     time.Duration
}

func (s *TTLMetricExtension[T]) cleanup(now time.Time) {
	if s.m == nil {
		return
	}

	for name, subMap := range s.m {
		expMap := s.expires[name]

		for key := range subMap {
			if expiry, ok := expMap[key]; !ok || !now.Before(expiry) {
				delete(subMap, key)
				delete(expMap, key)
			}
		}

		if len(subMap) == 0 {
			delete(s.m, name)
			delete(s.expires, name)
		}
	}
}

func (s *TTLMetricExtension[T]) ttl() time.Duration {
	if s.TTL <= 0 {
		return defaultMetricTTL
	}
	return s.TTL
}

func (s *TTLMetricExtension[T]) Get(name, key string) (T, bool) {
	s.rw.Lock()
	defer s.rw.Unlock()

	s.cleanup(time.Now())

	if s.m == nil {
		var temp T
		return temp, false
	}

	subMap, ok := s.m[name]
	if !ok {
		var temp T
		return temp, false
	}

	value, ok := subMap[key]
	return value, ok
}

func (s *TTLMetricExtension[T]) DeleteFromName(name string) {
	s.rw.Lock()
	defer s.rw.Unlock()

	s.cleanup(time.Now())

	delete(s.m, name)
	delete(s.expires, name)
}

func (s *TTLMetricExtension[T]) Reset() {
	s.rw.Lock()
	defer s.rw.Unlock()

	s.cleanup(time.Now())

	s.m = nil
	s.expires = nil
}

func (s *TTLMetricExtension[T]) Assignments(name string, data map[string]T) {
	s.rw.Lock()
	defer s.rw.Unlock()

	now := time.Now()
	s.cleanup(now)

	if s.m == nil {
		s.m = make(map[string]map[string]T, 10)
		s.expires = make(map[string]map[string]time.Time, 10)
	}

	if _, ok := s.m[name]; !ok {
		s.m[name] = make(map[string]T, 5)
		s.expires[name] = make(map[string]time.Time, 5)
	}

	expiry := now.Add(s.ttl())

	maps.Copy(s.m[name], data)

	for key := range data {
		s.expires[name][key] = expiry
	}
}

func (s *TTLMetricExtension[T]) Assignment(name, key string, value T) {
	s.rw.Lock()
	defer s.rw.Unlock()

	now := time.Now()
	s.cleanup(now)

	if s.m == nil {
		s.m = make(map[string]map[string]T, 10)
		s.expires = make(map[string]map[string]time.Time, 10)
	}

	if _, ok := s.m[name]; !ok {
		s.m[name] = make(map[string]T, 5)
		s.expires[name] = make(map[string]time.Time, 5)
	}

	s.m[name][key] = value
	s.expires[name][key] = now.Add(s.ttl())
}

func (s *TTLMetricExtension[T]) Print() string {
	s.rw.Lock()
	defer s.rw.Unlock()

	s.cleanup(time.Now())

	if s.m == nil {
		return "{}"
	}

	metricMsg, marshalErr := json.Marshal(s.m)
	if marshalErr != nil {
		panic(marshalErr)
	}

	return string(metricMsg)
}

var _ MetricExtension[int] = (*TTLMetricExtension[int])(nil)
