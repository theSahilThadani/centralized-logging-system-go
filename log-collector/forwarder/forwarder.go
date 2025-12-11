package forwarder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"log-collector/parser"
)

// Forwarder handles sending logs to central log server
type Forwarder struct {
	serverURL  string
	httpClient *http.Client
}

// NewForwarder creates a new Forwarder instance
func NewForwarder(serverURL string) *Forwarder {
	return &Forwarder{
		serverURL: serverURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 100,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

// Forward sends parsed log to central log server
func (f *Forwarder) Forward(ctx context.Context, log *parser.ParsedLog) error {
	// Marshal log to JSON
	payload, err := json.Marshal(log)
	if err != nil {
		return fmt.Errorf("failed to marshal log: %w", err)
	}

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, "POST", f.serverURL+"/ingest", bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := f.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request:  %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned status:  %d", resp.StatusCode)
	}

	return nil
}

// Close closes the forwarder connections
func (f *Forwarder) Close() {
	f.httpClient.CloseIdleConnections()
}
