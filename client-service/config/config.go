package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds application configuration
type Config struct {
	CollectorHost    string
	CollectorPort    string
	LogInterval      time.Duration
	ClientID         string
	EnableLoginLogs  bool
	EnableSyslogLogs bool
	MetricsPort      string
	ReconnectDelay   time.Duration
	MaxRetries       int
}

// Load reads configuration from environment variables with defaults
func Load() *Config {
	return &Config{
		CollectorHost:    getEnv("COLLECTOR_HOST", "localhost"),
		CollectorPort:    getEnv("COLLECTOR_PORT", "5140"),
		LogInterval:      getEnvDuration("LOG_INTERVAL", 2*time.Second),
		ClientID:         getEnv("CLIENT_ID", "client-001"),
		EnableLoginLogs:  getEnvBool("ENABLE_LOGIN_LOGS", true),
		EnableSyslogLogs: getEnvBool("ENABLE_SYSLOG_LOGS", true),
		MetricsPort:      getEnv("METRICS_PORT", "8082"),
		ReconnectDelay:   getEnvDuration("RECONNECT_DELAY", 5*time.Second),
		MaxRetries:       getEnvInt("MAX_RETRIES", 10),
	}
}

// getEnv retrieves env variable or returns default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvBool retrieves env variable as bool or returns default
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1"
	}
	return defaultValue
}

// getEnvInt retrieves env variable as int or returns default
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

// getEnvDuration retrieves env variable as duration or returns default
func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
