package main

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"client-service/config"
	"client-service/generators"
	"client-service/sender"
)

// ClientMetrics tracks client service metrics
type ClientMetrics struct {
	StartTime      time.Time        `json:"start_time"`
	LogsGenerated  int64            `json:"logs_generated"`
	LogsSent       int64            `json:"logs_sent"`
	LogsFailed     int64            `json:"logs_failed"`
	GeneratorStats map[string]int64 `json:"generator_stats"`
	mu             sync.RWMutex
}

func main() {
	// Load configuration
	cfg := config.Load()

	log.Printf("Starting Client Service [%s]", cfg.ClientID)
	log.Printf("Collector:  %s:%s, Interval: %v", cfg.CollectorHost, cfg.CollectorPort, cfg.LogInterval)

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize metrics
	metrics := &ClientMetrics{
		StartTime:      time.Now(),
		GeneratorStats: make(map[string]int64),
	}

	// Initialize TCP sender
	tcpSender := sender.NewTCPSender(
		cfg.CollectorHost,
		cfg.CollectorPort,
		cfg.ReconnectDelay,
		cfg.MaxRetries,
	)

	// Connect to collector
	if err := tcpSender.Connect(ctx); err != nil {
		log.Printf("Warning: Initial connection failed: %v.  Will retry.. .", err)
	}

	// Initialize generators based on configuration
	var activeGenerators []generators.LogGenerator

	hostname := cfg.ClientID
	if h, err := os.Hostname(); err == nil {
		hostname = h
	}

	if cfg.EnableLoginLogs {
		loginGen := generators.NewLinuxLoginGenerator(hostname)
		activeGenerators = append(activeGenerators, loginGen)
		log.Printf("Enabled generator:  %s", loginGen.Name())
	}

	if cfg.EnableSyslogLogs {
		syslogGen := generators.NewLinuxSyslogGenerator(hostname)
		activeGenerators = append(activeGenerators, syslogGen)
		log.Printf("Enabled generator: %s", syslogGen.Name())
	}

	if len(activeGenerators) == 0 {
		log.Fatal("No generators enabled.  Enable at least one log type.")
	}

	// Start metrics HTTP server
	go startMetricsServer(cfg.MetricsPort, metrics, tcpSender)

	// Start log generation
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		generateLogs(ctx, cfg, tcpSender, activeGenerators, metrics)
	}()

	// Start reconnection monitor
	wg.Add(1)
	go func() {
		defer wg.Done()
		monitorConnection(ctx, tcpSender, cfg.ReconnectDelay)
	}()

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down client service...")
	cancel()

	// Wait for goroutines to finish
	wg.Wait()

	// Close sender
	tcpSender.Close()

	log.Println("Client service shutdown complete")
}

// generateLogs generates and sends logs at configured interval
func generateLogs(ctx context.Context, cfg *config.Config, tcpSender *sender.TCPSender, gens []generators.LogGenerator, metrics *ClientMetrics) {
	// Create random source for generator selection
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Calculate interval with jitter
	baseInterval := cfg.LogInterval

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		// Random generator selection
		gen := gens[rng.Intn(len(gens))]

		// Generate log
		logMessage := gen.Generate()

		metrics.mu.Lock()
		metrics.LogsGenerated++
		metrics.GeneratorStats[gen.Name()]++
		metrics.mu.Unlock()

		// Send log
		if tcpSender.IsConnected() {
			if err := tcpSender.Send(logMessage); err != nil {
				log.Printf("Failed to send log: %v", err)
				metrics.mu.Lock()
				metrics.LogsFailed++
				metrics.mu.Unlock()
			} else {
				metrics.mu.Lock()
				metrics.LogsSent++
				metrics.mu.Unlock()
			}
		} else {
			metrics.mu.Lock()
			metrics.LogsFailed++
			metrics.mu.Unlock()
		}

		// Add jitter to interval (50% to 150% of base)
		jitter := time.Duration(float64(baseInterval) * (0.5 + rng.Float64()))

		select {
		case <-ctx.Done():
			return
		case <-time.After(jitter):
		}
	}
}

// monitorConnection monitors and restores connection
func monitorConnection(ctx context.Context, tcpSender *sender.TCPSender, reconnectDelay time.Duration) {
	ticker := time.NewTicker(reconnectDelay)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !tcpSender.IsConnected() {
				log.Println("Connection lost, attempting to reconnect...")
				if err := tcpSender.Reconnect(ctx); err != nil {
					log.Printf("Reconnection failed: %v", err)
				}
			}
		}
	}
}

// startMetricsServer starts HTTP server for metrics endpoint
func startMetricsServer(port string, metrics *ClientMetrics, tcpSender *sender.TCPSender) {
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		metrics.mu.RLock()
		response := map[string]interface{}{
			"start_time":      metrics.StartTime,
			"uptime_seconds":  time.Since(metrics.StartTime).Seconds(),
			"logs_generated":  metrics.LogsGenerated,
			"logs_sent":       metrics.LogsSent,
			"logs_failed":     metrics.LogsFailed,
			"generator_stats": metrics.GeneratorStats,
			"sender_stats":    tcpSender.GetStats(),
		}
		metrics.mu.RUnlock()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		status := "healthy"
		if !tcpSender.IsConnected() {
			status = "degraded"
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    status,
			"connected": tcpSender.IsConnected(),
		})
	})

	log.Printf("Metrics server listening on :%s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Printf("Metrics server error: %v", err)
	}
}
