package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"log-server/api"
	"log-server/metrics"
	"log-server/models"

	"github.com/gin-gonic/gin"
)

// MockStorage implements storage.Storage for testing
type MockStorage struct {
	logs []models.LogEntry
}

func NewMockStorage() *MockStorage {
	return &MockStorage{
		logs: make([]models.LogEntry, 0),
	}
}

func (m *MockStorage) Insert(ctx context.Context, log *models.LogEntry) error {
	m.logs = append(m.logs, *log)
	return nil
}

func (m *MockStorage) Query(ctx context.Context, query *models.LogQuery) ([]models.LogEntry, error) {
	result := make([]models.LogEntry, 0)
	for _, log := range m.logs {
		// Simple filtering for test
		if query.Service != "" && log.Service != query.Service {
			continue
		}
		if query.Level != "" && log.Severity != query.Level {
			continue
		}
		result = append(result, log)
	}
	return result, nil
}

func (m *MockStorage) GetTotalCount(ctx context.Context) (int64, error) {
	return int64(len(m.logs)), nil
}

func (m *MockStorage) GetCountByCategory(ctx context.Context) (map[string]int64, error) {
	result := make(map[string]int64)
	for _, log := range m.logs {
		result[log.EventCategory]++
	}
	return result, nil
}

func (m *MockStorage) GetCountBySeverity(ctx context.Context) (map[string]int64, error) {
	result := make(map[string]int64)
	for _, log := range m.logs {
		result[log.Severity]++
	}
	return result, nil
}

func (m *MockStorage) Close(ctx context.Context) error {
	return nil
}

func (m *MockStorage) Ping(ctx context.Context) error {
	return nil
}

// setupTestRouter creates a test router with mock storage
func setupTestRouter() (*gin.Engine, *api.Handler) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	store := NewMockStorage()
	m := metrics.NewMetrics()
	handler := api.NewHandler(store, m, 100, 2)

	api.SetupRoutes(router, handler)

	return router, handler
}

// TestIngestLog tests the POST /ingest endpoint
func TestIngestLog(t *testing.T) {
	router, handler := setupTestRouter()
	defer handler.Shutdown()

	log := models.LogEntry{
		Timestamp:     time.Now(),
		EventCategory: "login. audit",
		Username:      "testuser",
		Hostname:      "testhost",
		Severity:      "INFO",
		RawMessage:    "Test log message",
		Service:       "linux_login",
	}

	body, _ := json.Marshal(log)
	req, _ := http.NewRequest("POST", "/ingest", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusAccepted {
		t.Errorf("Expected status %d, got %d", http.StatusAccepted, w.Code)
	}
}

// TestIngestLogInvalidJSON tests invalid JSON handling
func TestIngestLogInvalidJSON(t *testing.T) {
	router, handler := setupTestRouter()
	defer handler.Shutdown()

	req, _ := http.NewRequest("POST", "/ingest", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestQueryLogs tests the GET /logs endpoint
func TestQueryLogs(t *testing.T) {
	router, handler := setupTestRouter()
	defer handler.Shutdown()

	req, _ := http.NewRequest("GET", "/logs? service=linux_login&limit=10", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

// TestHealthCheck tests the GET /health endpoint
func TestHealthCheck(t *testing.T) {
	router, handler := setupTestRouter()
	defer handler.Shutdown()

	req, _ := http.NewRequest("GET", "/health", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["status"] != "healthy" {
		t.Errorf("Expected status healthy, got %v", response["status"])
	}
}

// TestMetrics tests the GET /metrics endpoint
func TestMetrics(t *testing.T) {
	router, handler := setupTestRouter()
	defer handler.Shutdown()

	req, _ := http.NewRequest("GET", "/metrics", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}
