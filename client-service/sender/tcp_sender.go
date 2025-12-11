package sender

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// TCPSender handles TCP connection to log collector
type TCPSender struct {
	host           string
	port           string
	conn           net.Conn
	mu             sync.Mutex
	reconnectDelay time.Duration
	maxRetries     int
	isConnected    atomic.Bool
	sentCount      int64
	failedCount    int64
}

// NewTCPSender creates a new TCP sender instance
func NewTCPSender(host, port string, reconnectDelay time.Duration, maxRetries int) *TCPSender {
	return &TCPSender{
		host:           host,
		port:           port,
		reconnectDelay: reconnectDelay,
		maxRetries:     maxRetries,
	}
}

// Connect establishes connection to log collector
func (s *TCPSender) Connect(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	address := fmt.Sprintf("%s:%s", s.host, s.port)

	var lastErr error
	for i := 0; i < s.maxRetries; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		log.Printf("Attempting to connect to %s (attempt %d/%d)", address, i+1, s.maxRetries)

		dialer := net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}

		conn, err := dialer.DialContext(ctx, "tcp", address)
		if err != nil {
			lastErr = err
			log.Printf("Connection failed: %v", err)
			time.Sleep(s.reconnectDelay)
			continue
		}

		s.conn = conn
		s.isConnected.Store(true)
		log.Printf("Successfully connected to %s", address)
		return nil
	}

	return fmt.Errorf("failed to connect after %d attempts:  %v", s.maxRetries, lastErr)
}

// Send sends a log message to the collector
func (s *TCPSender) Send(message string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.conn == nil || !s.isConnected.Load() {
		atomic.AddInt64(&s.failedCount, 1)
		return fmt.Errorf("not connected")
	}

	// Set write deadline
	s.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))

	// Append newline as message delimiter
	_, err := s.conn.Write([]byte(message + "\n"))
	if err != nil {
		s.isConnected.Store(false)
		atomic.AddInt64(&s.failedCount, 1)
		return err
	}

	atomic.AddInt64(&s.sentCount, 1)
	return nil
}

// Reconnect attempts to reconnect to the collector
func (s *TCPSender) Reconnect(ctx context.Context) error {
	s.mu.Lock()
	if s.conn != nil {
		s.conn.Close()
		s.conn = nil
	}
	s.isConnected.Store(false)
	s.mu.Unlock()

	return s.Connect(ctx)
}

// IsConnected returns connection status
func (s *TCPSender) IsConnected() bool {
	return s.isConnected.Load()
}

// GetStats returns sender statistics
func (s *TCPSender) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"sent_count":   atomic.LoadInt64(&s.sentCount),
		"failed_count": atomic.LoadInt64(&s.failedCount),
		"is_connected": s.isConnected.Load(),
		"target":       fmt.Sprintf("%s:%s", s.host, s.port),
	}
}

// Close closes the TCP connection
func (s *TCPSender) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.isConnected.Store(false)
	if s.conn != nil {
		return s.conn.Close()
	}
	return nil
}
