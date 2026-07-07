package observability

import (
	"sync"
	"time"
)

type MetricsCollector interface {
	RecordDuration(executionID, metricName string, duration time.Duration)
	IncrementCounter(executionID, metricName string)
	GetMetrics(executionID string) map[string]any
}

type InMemoryMetrics struct {
	mu      sync.RWMutex
	metrics map[string]map[string]any // map[executionID]map[metricName]value
}

func NewInMemoryMetrics() *InMemoryMetrics {
	return &InMemoryMetrics{
		metrics: make(map[string]map[string]any),
	}
}

func (m *InMemoryMetrics) ensureExecution(executionID string) {
	if _, exists := m.metrics[executionID]; !exists {
		m.metrics[executionID] = make(map[string]any)
	}
}

func (m *InMemoryMetrics) RecordDuration(executionID, metricName string, duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensureExecution(executionID)
	m.metrics[executionID][metricName] = duration
}

func (m *InMemoryMetrics) IncrementCounter(executionID, metricName string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensureExecution(executionID)
	if val, ok := m.metrics[executionID][metricName]; ok {
		if count, isInt := val.(int); isInt {
			m.metrics[executionID][metricName] = count + 1
			return
		}
	}
	m.metrics[executionID][metricName] = 1
}

func (m *InMemoryMetrics) GetMetrics(executionID string) map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	if execMetrics, ok := m.metrics[executionID]; ok {
		// Return a copy to avoid concurrent map read/write if caller modifies
		clone := make(map[string]any, len(execMetrics))
		for k, v := range execMetrics {
			clone[k] = v
		}
		return clone
	}
	return map[string]any{}
}
