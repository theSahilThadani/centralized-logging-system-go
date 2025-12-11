package metrics

import (
	"sync"
	"sync/atomic"
	"time"
)

// Metrics tracks application metrics in a thread-safe manner
type Metrics struct {
	totalReceived int64
	categoryCount map[string]*int64
	severityCount map[string]*int64
	startTime     time.Time
	mu            sync.RWMutex
}

// NewMetrics creates a new Metrics instance
func NewMetrics() *Metrics {
	return &Metrics{
		categoryCount: make(map[string]*int64),
		severityCount: make(map[string]*int64),
		startTime:     time.Now(),
	}
}

// IncrementTotal safely increments total logs received
func (m *Metrics) IncrementTotal() {
	atomic.AddInt64(&m.totalReceived, 1)
}

// IncrementCategory safely increments count for a category
func (m *Metrics) IncrementCategory(category string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.categoryCount[category]; !exists {
		var count int64
		m.categoryCount[category] = &count
	}
	atomic.AddInt64(m.categoryCount[category], 1)
}

// IncrementSeverity safely increments count for a severity level
func (m *Metrics) IncrementSeverity(severity string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.severityCount[severity]; !exists {
		var count int64
		m.severityCount[severity] = &count
	}
	atomic.AddInt64(m.severityCount[severity], 1)
}

// GetTotal returns total logs received
func (m *Metrics) GetTotal() int64 {
	return atomic.LoadInt64(&m.totalReceived)
}

// GetCategoryCounts returns a copy of category counts
func (m *Metrics) GetCategoryCounts() map[string]int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]int64)
	for k, v := range m.categoryCount {
		result[k] = atomic.LoadInt64(v)
	}
	return result
}

// GetSeverityCounts returns a copy of severity counts
func (m *Metrics) GetSeverityCounts() map[string]int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]int64)
	for k, v := range m.severityCount {
		result[k] = atomic.LoadInt64(v)
	}
	return result
}

// GetLogsPerSecond calculates average logs processed per second
func (m *Metrics) GetLogsPerSecond() float64 {
	elapsed := time.Since(m.startTime).Seconds()
	if elapsed == 0 {
		return 0
	}
	return float64(m.GetTotal()) / elapsed
}
