package config

import (
	"os"
	"strconv"
)

// Config holds application configuration
type Config struct {
	ServerPort      string
	MongoURI        string
	MongoDatabase   string
	MongoCollection string
	WorkerPoolSize  int
	QueueSize       int
}

// Load reads configuration from environment variables with defaults
func Load() *Config {
	return &Config{
		ServerPort:      getEnv("SERVER_PORT", "8080"),
		MongoURI:        getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDatabase:   getEnv("MONGO_DATABASE", "logging_system"),
		MongoCollection: getEnv("MONGO_COLLECTION", "logs"),
		WorkerPoolSize:  getEnvInt("WORKER_POOL_SIZE", 10),
		QueueSize:       getEnvInt("QUEUE_SIZE", 1000),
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
