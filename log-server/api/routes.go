package api

import (
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all API routes
func SetupRoutes(router *gin.Engine, handler *Handler) {
	// Health check endpoint
	router.GET("/health", handler.HealthCheck)

	// Metrics endpoint
	router.GET("/metrics", handler.GetMetrics)

	// Log ingestion endpoint
	router.POST("/ingest", handler.IngestLog)

	// Log query endpoint
	router.GET("/logs", handler.QueryLogs)
}
