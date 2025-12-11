package api

import (
	"context"
	"net/http"
	"time"

	"log-server/metrics"
	"log-server/models"
	"log-server/storage"

	"github.com/gin-gonic/gin"
)

// Handler contains dependencies for API handlers
type Handler struct {
	storage    storage.Storage
	metrics    *metrics.Metrics
	logQueue   chan *models.LogEntry
	workerPool int
}

// NewHandler creates a new Handler instance
func NewHandler(store storage.Storage, m *metrics.Metrics, queueSize, workerPool int) *Handler {
	h := &Handler{
		storage:    store,
		metrics:    m,
		logQueue:   make(chan *models.LogEntry, queueSize),
		workerPool: workerPool,
	}

	// Start worker pool for async log processing
	h.startWorkers()

	return h
}

// startWorkers initializes the bounded worker pool
func (h *Handler) startWorkers() {
	for i := 0; i < h.workerPool; i++ {
		go h.worker(i)
	}
}

// worker processes logs from the queue
func (h *Handler) worker(id int) {
	for log := range h.logQueue {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

		if err := h.storage.Insert(ctx, log); err != nil {
			// Log error but continue processing
		}

		// Update metrics
		h.metrics.IncrementTotal()
		h.metrics.IncrementCategory(log.EventCategory)
		h.metrics.IncrementSeverity(log.Severity)

		cancel()
	}
}

// IngestLog handles POST /ingest - receives logs from collector
func (h *Handler) IngestLog(c *gin.Context) {
	var log models.LogEntry

	if err := c.ShouldBindJSON(&log); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid log format:  " + err.Error()})
		return
	}

	// Non-blocking send to queue with backpressure handling
	select {
	case h.logQueue <- &log:
		c.JSON(http.StatusAccepted, gin.H{"status": "accepted"})
	default:
		// Queue is full - apply backpressure
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Server overloaded, try again later"})
	}
}

// QueryLogs handles GET /logs - retrieves logs with filters
func (h *Handler) QueryLogs(c *gin.Context) {
	var query models.LogQuery

	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	// Handle is. blacklisted parameter manually since it has a dot
	if blacklisted := c.Query("is.blacklisted"); blacklisted != "" {
		val := blacklisted == "true"
		query.IsBlacklisted = &val
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	logs, err := h.storage.Query(ctx, &query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query logs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"count": len(logs),
		"logs":  logs,
	})
}

// GetMetrics handles GET /metrics - returns system metrics
func (h *Handler) GetMetrics(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// Get counts from storage for persistence
	totalFromDB, _ := h.storage.GetTotalCount(ctx)
	categoryFromDB, _ := h.storage.GetCountByCategory(ctx)
	severityFromDB, _ := h.storage.GetCountBySeverity(ctx)

	response := models.MetricsResponse{
		TotalLogsReceived:   totalFromDB,
		LogsByCategory:      categoryFromDB,
		LogsBySeverity:      severityFromDB,
		LogsProcessedPerSec: h.metrics.GetLogsPerSecond(),
	}

	c.JSON(http.StatusOK, response)
}

// HealthCheck handles GET /health - returns service health
func (h *Handler) HealthCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.storage.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "unhealthy",
			"storage": "disconnected",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":     "healthy",
		"storage":    "connected",
		"queue_size": len(h.logQueue),
	})
}

// Shutdown gracefully shuts down the handler
func (h *Handler) Shutdown() {
	close(h.logQueue)
}
