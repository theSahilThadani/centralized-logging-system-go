package worker

import (
	"context"
	"log"
	"sync"
	"time"

	"log-collector/enricher"
	"log-collector/forwarder"
	"log-collector/metrics"
	"log-collector/parser"
)

// Job represents a log processing job
type Job struct {
	Data []byte
}

// Pool manages a bounded pool of workers for log processing
type Pool struct {
	jobQueue   chan Job
	parser     *parser.Parser
	enricher   *enricher.Enricher
	forwarder  *forwarder.Forwarder
	metrics    *metrics.Metrics
	numWorkers int
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewPool creates a new worker pool
func NewPool(numWorkers, queueSize int, p *parser.Parser, e *enricher.Enricher, f *forwarder.Forwarder, m *metrics.Metrics) *Pool {
	ctx, cancel := context.WithCancel(context.Background())

	pool := &Pool{
		jobQueue:   make(chan Job, queueSize),
		parser:     p,
		enricher:   e,
		forwarder:  f,
		metrics:    m,
		numWorkers: numWorkers,
		ctx:        ctx,
		cancel:     cancel,
	}

	return pool
}

// Start initializes and starts the worker pool
func (p *Pool) Start() {
	log.Printf("Starting worker pool with %d workers and queue size %d", p.numWorkers, cap(p.jobQueue))

	for i := 0; i < p.numWorkers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

// worker processes jobs from the queue
func (p *Pool) worker(id int) {
	defer p.wg.Done()

	for {
		select {
		case <-p.ctx.Done():
			log.Printf("Worker %d shutting down", id)
			return
		case job, ok := <-p.jobQueue:
			if !ok {
				log.Printf("Worker %d:  job queue closed", id)
				return
			}
			p.processJob(job)
		}
	}
}

// processJob handles a single log processing job
func (p *Pool) processJob(job Job) {
	// Parse the log
	parsed, err := p.parser.Parse(job.Data)
	if err != nil {
		log.Printf("Failed to parse log: %v", err)
		p.metrics.IncrementFailed()
		return
	}

	if parsed == nil {
		return
	}

	// Enrich with blacklist info
	p.enricher.Enrich(parsed)

	// Update metrics
	p.metrics.IncrementCategory(parsed.EventCategory)
	p.metrics.IncrementSeverity(parsed.Severity)

	// Forward to log server
	ctx, cancel := context.WithTimeout(p.ctx, 5*time.Second)
	defer cancel()

	if err := p.forwarder.Forward(ctx, parsed); err != nil {
		log.Printf("Failed to forward log: %v", err)
		p.metrics.IncrementFailed()
		return
	}

	p.metrics.IncrementForwarded()
}

// Submit adds a job to the queue with backpressure handling
func (p *Pool) Submit(data []byte) bool {
	p.metrics.IncrementReceived()

	select {
	case p.jobQueue <- Job{Data: data}:
		return true
	default:
		// Queue is full - apply backpressure
		log.Println("Worker pool queue full, dropping log")
		p.metrics.IncrementFailed()
		return false
	}
}

// Stop gracefully shuts down the worker pool
func (p *Pool) Stop() {
	log.Println("Stopping worker pool...")
	p.cancel()
	close(p.jobQueue)
	p.wg.Wait()
	log.Println("Worker pool stopped")
}

// QueueSize returns current queue size
func (p *Pool) QueueSize() int {
	return len(p.jobQueue)
}

// QueueCapacity returns queue capacity
func (p *Pool) QueueCapacity() int {
	return cap(p.jobQueue)
}
