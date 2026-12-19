package metric

import (
	"strconv"
	"strings"
	"testing"
)

func TestMetricAssignment(t *testing.T) {
	m := &SimpleMetricExtension[float64]{}

	m.Assignment("cpu", "usage", 10)
	m.Assignment("cpu", "usage", 20)

	result := m.Print()

	if !strings.Contains(result, "20") {
		t.Errorf("expected assigned value 20, got %s", result)
	}

	if strings.Contains(result, "10") {
		t.Errorf("old value 10 should have been replaced, got %s", result)
	}
}

func TestMetricAssignments(t *testing.T) {
	m := &SimpleMetricExtension[float64]{}

	m.Assignments("system", map[string]float64{
		"cpu":    50,
		"memory": 70,
	})

	m.Assignments("system", map[string]float64{
		"cpu": 90,
	})

	result := m.Print()

	if !strings.Contains(result, "90") {
		t.Errorf("expected updated cpu value 90, got %s", result)
	}

	if !strings.Contains(result, "70") {
		t.Errorf("expected memory value 70 to remain, got %s", result)
	}
}

func TestMetricDeleteFromName(t *testing.T) {
	m := &SimpleMetricExtension[float64]{}

	m.Assignments("system", map[string]float64{
		"cpu":    50,
		"memory": 70,
	})

	m.Assignments("network", map[string]float64{
		"traffic": 100,
	})

	m.DeleteFromName("system")

	result := m.Print()

	if strings.Contains(result, "system") {
		t.Errorf("expected system metric to be deleted, got %s", result)
	}

	if !strings.Contains(result, "network") {
		t.Errorf("expected network metric to remain, got %s", result)
	}
}

func TestMetricReset(t *testing.T) {
	m := &SimpleMetricExtension[float64]{}

	m.Assignment("cpu", "usage", 50)
	m.Assignment("memory", "usage", 70)

	m.Reset()

	result := m.Print()

	if result != "{}" {
		t.Errorf("expected empty result after reset, got %s", result)
	}
}

func TestMetricPrint(t *testing.T) {
	m := &SimpleMetricExtension[float64]{}

	m.Assignment("system", "cpu", 50)
	m.Assignment("system", "memory", 80)

	result := m.Print()

	if result == "" {
		t.Error("expected non-empty print result")
	}

	if !strings.Contains(result, "system") {
		t.Errorf("expected system in result, got %s", result)
	}

	if !strings.Contains(result, "cpu") {
		t.Errorf("expected cpu in result, got %s", result)
	}

	if !strings.Contains(result, "memory") {
		t.Errorf("expected memory in result, got %s", result)
	}
}

func TestMetricEmptyOperations(t *testing.T) {
	m := &SimpleMetricExtension[float64]{}

	m.DeleteFromName("not-exist")
	m.Assignments("empty", map[string]float64{})
	m.Assignments("empty", map[string]float64{})
	m.Reset()

	if result := m.Print(); result != "{}" {
		t.Errorf("expected empty result, got %s", result)
	}
}

func formatFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}
