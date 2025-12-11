package storage

import (
	"context"
	"log-server/models"
)

// Storage defines the interface for log storage operations
type Storage interface {
	// Insert adds a new log entry to storage
	Insert(ctx context.Context, log *models.LogEntry) error

	// Query retrieves logs based on filter criteria
	Query(ctx context.Context, query *models.LogQuery) ([]models.LogEntry, error)

	// GetTotalCount returns total number of logs
	GetTotalCount(ctx context.Context) (int64, error)

	// GetCountByCategory returns log counts grouped by category
	GetCountByCategory(ctx context.Context) (map[string]int64, error)

	// GetCountBySeverity returns log counts grouped by severity
	GetCountBySeverity(ctx context.Context) (map[string]int64, error)

	// Close closes the storage connection
	Close(ctx context.Context) error

	// Ping checks if storage is accessible
	Ping(ctx context.Context) error
}
