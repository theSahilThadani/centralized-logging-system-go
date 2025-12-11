package config

import (
	"os"
	"strconv"
	"strings"
)

// Config holds application configuration
type Config struct {
	TCPPort        string
	UDPPort        string
	LogServerURL   string
	WorkerPoolSize int
	QueueSize      int
	BlacklistUsers []string
	BlacklistIPs   []string
	MetricsPort    string
}

// Load reads configuration from environment variables with defaults
func Load() *Config {
	return &Config{
		TCPPort:        getEnv("TCP_PORT", "5140"),
		UDPPort:        getEnv("UDP_PORT", "5141"),
		LogServerURL:   getEnv("LOG_SERVER_URL", "http://localhost:8080"),
		WorkerPoolSize: getEnvInt("WORKER_POOL_SIZE", 10),
		QueueSize:      getEnvInt("QUEUE_SIZE", 1000),
		BlacklistUsers: getEnvSlice("BLACKLIST_USERS", []string{"admin", "root", "suspicious_user"}),
		BlacklistIPs:   getEnvSlice("BLACKLIST_IPS", []string{"192.168.1.100", "10.0.0.50"}),
		MetricsPort:    getEnv("METRICS_PORT", "8081"),
	}
}

// getEnv retrieves env variable or returns default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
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

// getEnvSlice retrieves env variable as slice or returns default
func getEnvSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}
