package generators

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestLinuxLoginGenerator tests login log generation
func TestLinuxLoginGenerator(t *testing.T) {
	gen := NewLinuxLoginGenerator("testhost")

	if gen.Name() != "linux_login" {
		t.Errorf("Expected name 'linux_login', got '%s'", gen.Name())
	}

	// Generate multiple logs and verify format
	for i := 0; i < 10; i++ {
		log := gen.Generate()

		// Should be valid JSON
		var parsed map[string]string
		if err := json.Unmarshal([]byte(log), &parsed); err != nil {
			t.Errorf("Generated log is not valid JSON: %v", err)
		}

		// Should have message field
		if _, ok := parsed["message"]; !ok {
			t.Error("Generated log missing 'message' field")
		}

		// Message should contain priority
		if !strings.Contains(parsed["message"], "<") {
			t.Error("Generated log missing syslog priority")
		}
	}
}

// TestLinuxSyslogGenerator tests syslog generation
func TestLinuxSyslogGenerator(t *testing.T) {
	gen := NewLinuxSyslogGenerator("testhost")

	if gen.Name() != "linux_syslog" {
		t.Errorf("Expected name 'linux_syslog', got '%s'", gen.Name())
	}

	// Generate multiple logs
	for i := 0; i < 10; i++ {
		log := gen.Generate()

		var parsed map[string]string
		if err := json.Unmarshal([]byte(log), &parsed); err != nil {
			t.Errorf("Generated log is not valid JSON: %v", err)
		}

		if _, ok := parsed["message"]; !ok {
			t.Error("Generated log missing 'message' field")
		}
	}
}

// TestLoginGeneratorVariety tests that generator produces varied output
func TestLoginGeneratorVariety(t *testing.T) {
	gen := NewLinuxLoginGenerator("testhost")

	seen := make(map[string]bool)
	for i := 0; i < 50; i++ {
		log := gen.Generate()
		seen[log] = true
	}

	// Should produce varied logs
	if len(seen) < 10 {
		t.Errorf("Generator not producing enough variety:  only %d unique logs in 50 generations", len(seen))
	}
}

// TestSyslogGeneratorCategories tests that syslog generator covers all categories
func TestSyslogGeneratorCategories(t *testing.T) {
	gen := NewLinuxSyslogGenerator("testhost")

	hasKernel := false
	hasCron := false
	hasAuth := false

	// Generate enough logs to cover all categories
	for i := 0; i < 100; i++ {
		log := gen.Generate()

		var parsed map[string]string
		json.Unmarshal([]byte(log), &parsed)
		msg := parsed["message"]

		if strings.Contains(msg, "kernel") {
			hasKernel = true
		}
		if strings.Contains(msg, "CRON") || strings.Contains(msg, "anacron") {
			hasCron = true
		}
		if strings.Contains(msg, "systemd") || strings.Contains(msg, "polkitd") || strings.Contains(msg, "dbus") {
			hasAuth = true
		}
	}

	if !hasKernel {
		t.Error("Generator did not produce any kernel logs")
	}
	if !hasCron {
		t.Error("Generator did not produce any cron logs")
	}
	if !hasAuth {
		t.Error("Generator did not produce any auth/system logs")
	}
}
