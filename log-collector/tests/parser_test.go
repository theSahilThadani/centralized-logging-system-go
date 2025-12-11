package tests

import (
	"testing"

	"log-collector/parser"
)

func TestParserLinuxLogin(t *testing.T) {
	p := parser.NewParser()

	input := `{"message": "<86> aiops9242 sudo:  pam_unix(sudo:session): session opened for user root(uid=0) by motadata(uid=1000)"}`

	parsed, err := p.Parse([]byte(input))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if parsed == nil {
		t.Fatal("Parsed result is nil")
	}

	if parsed.Hostname != "aiops9242" {
		t.Errorf("Expected hostname 'aiops9242', got '%s'", parsed.Hostname)
	}

	if parsed.EventCategory != "login. audit" {
		t.Errorf("Expected category 'login.audit', got '%s'", parsed.EventCategory)
	}

	if parsed.Service != "linux_login" {
		t.Errorf("Expected service 'linux_login', got '%s'", parsed.Service)
	}
}

func TestParserLinuxLogout(t *testing.T) {
	p := parser.NewParser()

	input := `{"message": "<86> server01 sshd[1234]: session closed for user admin"}`

	parsed, err := p.Parse([]byte(input))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if parsed.EventCategory != "logout.audit" {
		t.Errorf("Expected category 'logout.audit', got '%s'", parsed.EventCategory)
	}

	if parsed.Service != "linux_logout" {
		t.Errorf("Expected service 'linux_logout', got '%s'", parsed.Service)
	}
}

func TestParserWindowsLogin(t *testing.T) {
	p := parser.NewParser()

	input := `{"message": "<134> WIN-EQ5V3RA5F7H Microsoft-Windows-Security-Auditing: A user account was successfully logged on.  Account Name:  Motadata"}`

	parsed, err := p.Parse([]byte(input))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if parsed.EventCategory != "login.audit" {
		t.Errorf("Expected category 'login.audit', got '%s'", parsed.EventCategory)
	}

	if parsed.Service != "windows_login" {
		t.Errorf("Expected service 'windows_login', got '%s'", parsed.Service)
	}

	if parsed.Username != "Motadata" {
		t.Errorf("Expected username 'Motadata', got '%s'", parsed.Username)
	}
}

func TestParserSeverityExtraction(t *testing.T) {
	p := parser.NewParser()

	tests := []struct {
		input    string
		expected string
	}{
		{`{"message": "<86> host process:  test message"}`, "INFO"},
		{`{"message": "<83> host process: error occurred"}`, "ERROR"},
		{`{"message": "<84> host process: warning issued"}`, "WARNING"},
	}

	for _, tt := range tests {
		parsed, err := p.Parse([]byte(tt.input))
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}

		if parsed.Severity != tt.expected {
			t.Errorf("For input %s: expected severity '%s', got '%s'", tt.input, tt.expected, parsed.Severity)
		}
	}
}

func TestParserEmptyMessage(t *testing.T) {
	p := parser.NewParser()

	input := `{"message": ""}`

	parsed, err := p.Parse([]byte(input))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if parsed != nil {
		t.Error("Expected nil for empty message")
	}
}

func TestParserInvalidJSON(t *testing.T) {
	p := parser.NewParser()

	// Should treat non-JSON as raw message
	input := `<86> server01 sshd:  test message`

	parsed, err := p.Parse([]byte(input))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if parsed == nil {
		t.Fatal("Parsed result should not be nil for raw message")
	}

	if parsed.RawMessage != input {
		t.Errorf("Expected raw message to be preserved")
	}
}
