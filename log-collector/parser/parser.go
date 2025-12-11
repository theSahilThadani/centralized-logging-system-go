package parser

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"
)

// ParsedLog represents a parsed log entry
type ParsedLog struct {
	Timestamp       time.Time `json:"timestamp"`
	EventCategory   string    `json:"event.category"`
	EventSourceType string    `json:"event.source.type"`
	Username        string    `json:"username"`
	Hostname        string    `json:"hostname"`
	Severity        string    `json:"severity"`
	RawMessage      string    `json:"raw.message"`
	Service         string    `json:"service"`
	IsBlacklisted   bool      `json:"is.blacklisted"`
}

// RawLog represents incoming raw log message
type RawLog struct {
	Message string `json:"message"`
}

// Parser handles log parsing operations
type Parser struct {
	// Regex patterns for different log types
	syslogPattern   *regexp.Regexp
	loginPattern    *regexp.Regexp
	logoutPattern   *regexp.Regexp
	sudoPattern     *regexp.Regexp
	authPattern     *regexp.Regexp
	priorityPattern *regexp.Regexp
}

// NewParser creates a new Parser instance with compiled regex patterns
func NewParser() *Parser {
	return &Parser{
		// Pattern to extract priority from syslog format <priority>
		priorityPattern: regexp.MustCompile(`^<(\d+)>\s*`),
		// Pattern for hostname extraction
		syslogPattern: regexp.MustCompile(`^<\d+>\s*(\S+)\s+(\S+)(?:\[\d+\])?:\s*(.+)$`),
		// Pattern for login events
		loginPattern: regexp.MustCompile(`(?i)(session opened|logged in|login|authentication success|successfully logged on)`),
		// Pattern for logout events
		logoutPattern: regexp.MustCompile(`(?i)(session closed|logged out|logout|session terminated)`),
		// Pattern for sudo events
		sudoPattern: regexp.MustCompile(`(?i)sudo`),
		// Pattern for auth events
		authPattern: regexp.MustCompile(`(?i)(auth|pam_unix|authentication|security)`),
	}
}

// Parse parses raw log data into structured format
func (p *Parser) Parse(data []byte) (*ParsedLog, error) {
	// Try to parse as JSON first
	var rawLog RawLog
	if err := json.Unmarshal(data, &rawLog); err != nil {
		// If not JSON treat entire data as message
		rawLog.Message = string(data)
	}

	message := strings.TrimSpace(rawLog.Message)
	if message == "" {
		return nil, nil
	}

	parsed := &ParsedLog{
		Timestamp:  time.Now().UTC(),
		RawMessage: message,
		Severity:   p.extractSeverity(message),
	}

	// Extract hostname and process from syslog format
	if matches := p.syslogPattern.FindStringSubmatch(message); len(matches) >= 4 {
		parsed.Hostname = matches[1]
		parsed.EventSourceType = matches[2]
	} else {
		parsed.Hostname = "unknown"
		parsed.EventSourceType = "unknown"
	}

	// Determine event category and service
	parsed.EventCategory, parsed.Service = p.categorizeLog(message)

	// Extract username
	parsed.Username = p.extractUsername(message)

	return parsed, nil
}

// extractSeverity determines log severity from priority or content
func (p *Parser) extractSeverity(message string) string {
	// Extract priority from syslog format
	if matches := p.priorityPattern.FindStringSubmatch(message); len(matches) >= 2 {
		priority := 0
		for _, c := range matches[1] {
			priority = priority*10 + int(c-'0')
		}
		// Syslog severity is priority % 8
		severity := priority % 8
		switch severity {
		case 0:
			return "EMERGENCY"
		case 1:
			return "ALERT"
		case 2:
			return "CRITICAL"
		case 3:
			return "ERROR"
		case 4:
			return "WARNING"
		case 5:
			return "NOTICE"
		case 6:
			return "INFO"
		case 7:
			return "DEBUG"
		}
	}

	// Fallback content-based detection
	lowerMsg := strings.ToLower(message)
	if strings.Contains(lowerMsg, "error") || strings.Contains(lowerMsg, "fail") {
		return "ERROR"
	}
	if strings.Contains(lowerMsg, "warn") {
		return "WARNING"
	}
	if strings.Contains(lowerMsg, "crit") {
		return "CRITICAL"
	}

	return "INFO"
}

// categorizeLog determines event category and service type
func (p *Parser) categorizeLog(message string) (category string, service string) {
	lowerMsg := strings.ToLower(message)

	// Check for Windows logs
	if strings.Contains(lowerMsg, "windows") || strings.Contains(lowerMsg, "win-") {
		if p.loginPattern.MatchString(message) {
			return "login. audit", "windows_login"
		}
		if p.logoutPattern.MatchString(message) {
			return "logout.audit", "windows_logout"
		}
		if strings.Contains(lowerMsg, "file") {
			return "file.audit", "windows_file"
		}
		if strings.Contains(lowerMsg, "user") {
			return "user.audit", "windows_user"
		}
		return "event.log", "windows_event"
	}

	// Linux log categorization
	if p.loginPattern.MatchString(message) {
		return "login.audit", "linux_login"
	}
	if p.logoutPattern.MatchString(message) {
		return "logout.audit", "linux_logout"
	}
	if p.sudoPattern.MatchString(message) {
		return "sudo.audit", "linux_sudo"
	}
	if p.authPattern.MatchString(message) {
		return "auth.audit", "linux_auth"
	}
	if strings.Contains(lowerMsg, "kernel") {
		return "kernel. log", "linux_kernel"
	}
	if strings.Contains(lowerMsg, "cron") {
		return "cron.log", "linux_cron"
	}

	return "syslog", "linux_syslog"
}

// extractUsername attempts to extract username from log message
func (p *Parser) extractUsername(message string) string {
	// Pattern for "user X" or "user=X" or "for user X"
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)user[=:\s]+(\w+)`),
		regexp.MustCompile(`(?i)for\s+(\w+)(?:\s|$)`),
		regexp.MustCompile(`(?i)by\s+(\w+)\(`),
		regexp.MustCompile(`(?i)Account Name:\s*(\w+)`),
		regexp.MustCompile(`(?i)session opened for user (\w+)`),
	}

	for _, pattern := range patterns {
		if matches := pattern.FindStringSubmatch(message); len(matches) >= 2 {
			username := matches[1]
			// Filter out common non-username matches
			if username != "root" && username != "session" && username != "unknown" {
				return username
			}
			if username == "root" {
				return username
			}
		}
	}

	return "unknown"
}
