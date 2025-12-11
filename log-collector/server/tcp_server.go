package server

import (
	"bufio"
	"context"
	"io"
	"log"
	"net"
	"sync"
	"time"

	"log-collector/worker"
)

// TCPServer handles incoming TCP connections for log collection
type TCPServer struct {
	address  string
	listener net.Listener
	pool     *worker.Pool
	wg       sync.WaitGroup
	ctx      context.Context
	cancel   context.CancelFunc
	maxConns int
	connSem  chan struct{}
}

// NewTCPServer creates a new TCP server instance
func NewTCPServer(address string, pool *worker.Pool, maxConns int) *TCPServer {
	ctx, cancel := context.WithCancel(context.Background())

	return &TCPServer{
		address:  address,
		pool:     pool,
		ctx:      ctx,
		cancel:   cancel,
		maxConns: maxConns,
		connSem:  make(chan struct{}, maxConns),
	}
}

// Start begins listening for TCP connections
func (s *TCPServer) Start() error {
	var err error
	s.listener, err = net.Listen("tcp", s.address)
	if err != nil {
		return err
	}

	log.Printf("TCP Server listening on %s (max connections: %d)", s.address, s.maxConns)

	s.wg.Add(1)
	go s.acceptLoop()

	return nil
}

// acceptLoop accepts incoming connections
func (s *TCPServer) acceptLoop() {
	defer s.wg.Done()

	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			// Set accept deadline to allow checking context
			s.listener.(*net.TCPListener).SetDeadline(time.Now().Add(1 * time.Second))

			conn, err := s.listener.Accept()
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					continue
				}
				if s.ctx.Err() != nil {
					return
				}
				log.Printf("Accept error: %v", err)
				continue
			}

			// Try to acquire semaphore for connection limiting
			select {
			case s.connSem <- struct{}{}:
				s.wg.Add(1)
				go s.handleConnection(conn)
			default:
				log.Println("Max connections reached, rejecting connection")
				conn.Close()
			}
		}
	}
}

// handleConnection processes a single TCP connection
func (s *TCPServer) handleConnection(conn net.Conn) {
	defer s.wg.Done()
	defer func() { <-s.connSem }()
	defer conn.Close()

	remoteAddr := conn.RemoteAddr().String()
	log.Printf("New connection from %s", remoteAddr)

	reader := bufio.NewReader(conn)

	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			// Set read deadline
			conn.SetReadDeadline(time.Now().Add(30 * time.Second))

			// Read until newline
			line, err := reader.ReadBytes('\n')
			if err != nil {
				if err == io.EOF {
					log.Printf("Connection closed by %s", remoteAddr)
					return
				}
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					continue
				}
				log.Printf("Read error from %s: %v", remoteAddr, err)
				return
			}

			// Submit to worker pool
			if len(line) > 0 {
				s.pool.Submit(line)
			}
		}
	}
}

// Stop gracefully shuts down the TCP server
func (s *TCPServer) Stop() {
	log.Println("Stopping TCP server...")
	s.cancel()

	if s.listener != nil {
		s.listener.Close()
	}

	s.wg.Wait()
	log.Println("TCP server stopped")
}
