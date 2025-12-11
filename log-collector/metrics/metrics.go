package metrics

import (
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Metrics tracks collector metrics in a thread-safe manner
type Metrics struct {
	totalReceived  int64
	totalForwarded int64
	totalFailed    int64
	categoryCount  map[string]*int64
	severityCount  map[string]*int64
	startTime      time.Time
	mu             sync.RWMutex
}

// NewMetrics creates a new Metrics instance
func NewMetrics() *Metrics {
	return &Metrics{
		categoryCount: make(map[string]*int64),
		severityCount: make(map[string]*int64),
		startTime:     time.Now(),
	}
}

// IncrementReceived safely increments total logs received
func (m *Metrics) IncrementReceived() {
	atomic.AddInt64(&m.totalReceived, 1)
}

// IncrementForwarded safely increments total logs forwarded
func (m *Metrics) IncrementForwarded() {
	atomic.AddInt64(&m.totalForwarded, 1)
}

// IncrementFailed safely increments total logs failed
func (m *Metrics) IncrementFailed() {
	atomic.AddInt64(&m.totalFailed, 1)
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

// GetStats returns current metrics as a map
func (m *Metrics) GetStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	categoryStats := make(map[string]int64)
	for k, v := range m.categoryCount {
		categoryStats[k] = atomic.LoadInt64(v)
	}

	severityStats := make(map[string]int64)
	for k, v := range m.severityCount {
		severityStats[k] = atomic.LoadInt64(v)
	}

	elapsed := time.Since(m.startTime).Seconds()
	logsPerSec := float64(0)
	if elapsed > 0 {
		logsPerSec = float64(atomic.LoadInt64(&m.totalReceived)) / elapsed
	}

	return map[string]interface{}{
		"total_logs_received":    atomic.LoadInt64(&m.totalReceived),
		"total_logs_forwarded":   atomic.LoadInt64(&m.totalForwarded),
		"total_logs_failed":      atomic.LoadInt64(&m.totalFailed),
		"logs_by_category":       categoryStats,
		"logs_by_severity":       severityStats,
		"logs_processed_per_sec": logsPerSec,
		"uptime_seconds":         elapsed,
	}
}

// ServeHTTP implements http.Handler for metrics endpoint
func (m *Metrics) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m.GetStats())
}
