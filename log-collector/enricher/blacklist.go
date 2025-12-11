package enricher

import (
	"strings"
	"sync"

	"log-collector/parser"
)

// Enricher handles log enrichment with blacklist checking
type Enricher struct {
	blacklistUsers map[string]bool
	blacklistIPs   map[string]bool
	mu             sync.RWMutex
}

// NewEnricher creates a new Enricher with blacklist data
func NewEnricher(users, ips []string) *Enricher {
	e := &Enricher{
		blacklistUsers: make(map[string]bool),
		blacklistIPs:   make(map[string]bool),
	}

	for _, user := range users {
		e.blacklistUsers[strings.ToLower(strings.TrimSpace(user))] = true
	}

	for _, ip := range ips {
		e.blacklistIPs[strings.TrimSpace(ip)] = true
	}

	return e
}

// Enrich checks if log contains blacklisted user or IP
func (e *Enricher) Enrich(log *parser.ParsedLog) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	// Check username against blacklist
	if log.Username != "" && log.Username != "unknown" {
		if e.blacklistUsers[strings.ToLower(log.Username)] {
			log.IsBlacklisted = true
			return
		}
	}

	// Check if raw message contains any blacklisted IP
	for ip := range e.blacklistIPs {
		if strings.Contains(log.RawMessage, ip) {
			log.IsBlacklisted = true
			return
		}
	}
}

// AddUser adds a user to the blacklist
func (e *Enricher) AddUser(user string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.blacklistUsers[strings.ToLower(strings.TrimSpace(user))] = true
}

// AddIP adds an IP to the blacklist
func (e *Enricher) AddIP(ip string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.blacklistIPs[strings.TrimSpace(ip)] = true
}

// RemoveUser removes a user from the blacklist
func (e *Enricher) RemoveUser(user string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.blacklistUsers, strings.ToLower(strings.TrimSpace(user)))
}

// RemoveIP removes an IP from the blacklist
func (e *Enricher) RemoveIP(ip string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.blacklistIPs, strings.TrimSpace(ip))
}
