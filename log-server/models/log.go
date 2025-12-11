package models

import "time"

// LogEntry represents a parsed and enriched log entry
type LogEntry struct {
	ID              string    `json:"id" bson:"_id,omitempty"`
	Timestamp       time.Time `json:"timestamp" bson:"timestamp"`
	EventCategory   string    `json:"event.category" bson:"event_category"`
	EventSourceType string    `json:"event.source.type" bson:"event_source_type"`
	Username        string    `json:"username" bson:"username"`
	Hostname        string    `json:"hostname" bson:"hostname"`
	Severity        string    `json:"severity" bson:"severity"`
	RawMessage      string    `json:"raw.message" bson:"raw_message"`
	IsBlacklisted   bool      `json:"is.blacklisted" bson:"is_blacklisted"`
	Service         string    `json:"service" bson:"service"`
	ReceivedAt      time.Time `json:"received_at" bson:"received_at"`
}

// LogQuery represents query parameters for filtering logs
type LogQuery struct {
	Service       string `form:"service"`
	Level         string `form:"level"`
	Username      string `form:"username"`
	IsBlacklisted *bool  `form:"is.blacklisted"`
	Limit         int    `form:"limit"`
	Sort          string `form:"sort"`
}

// MetricsResponse represents the metrics endpoint response
type MetricsResponse struct {
	TotalLogsReceived   int64            `json:"total_logs_received"`
	LogsByCategory      map[string]int64 `json:"logs_by_category"`
	LogsBySeverity      map[string]int64 `json:"logs_by_severity"`
	LogsProcessedPerSec float64          `json:"logs_processed_per_sec"`
}
