package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"log-collector/config"
	"log-collector/enricher"
	"log-collector/forwarder"
	"log-collector/metrics"
	"log-collector/parser"
	"log-collector/server"
	"log-collector/worker"
)

func main() {
	// Load configuration
	cfg := config.Load()

	log.Println("Starting Log Collector...")
	log.Printf("TCP Port: %s, Log Server:  %s", cfg.TCPPort, cfg.LogServerURL)

	// Initialize components
	p := parser.NewParser()
	e := enricher.NewEnricher(cfg.BlacklistUsers, cfg.BlacklistIPs)
	f := forwarder.NewForwarder(cfg.LogServerURL)
	m := metrics.NewMetrics()

	// Create and start worker pool
	pool := worker.NewPool(cfg.WorkerPoolSize, cfg.QueueSize, p, e, f, m)
	pool.Start()

	// Create and start TCP server
	tcpServer := server.NewTCPServer(":"+cfg.TCPPort, pool, 100)
	if err := tcpServer.Start(); err != nil {
		log.Fatalf("Failed to start TCP server: %v", err)
	}

	// Start metrics HTTP server
	go func() {
		http.Handle("/metrics", m)
		http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"status": "healthy"}`))
		})
		log.Printf("Metrics server listening on :%s", cfg.MetricsPort)
		if err := http.ListenAndServe(": "+cfg.MetricsPort, nil); err != nil {
			log.Printf("Metrics server error: %v", err)
		}
	}()

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down...")

	// Graceful shutdown
	tcpServer.Stop()
	pool.Stop()
	f.Close()

	log.Println("Log Collector shutdown complete")
}
