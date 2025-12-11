package generators

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

// LinuxLoginGenerator generates Linux login/logout audit logs
type LinuxLoginGenerator struct {
	hostname  string
	users     []string
	processes []string
	rand      *rand.Rand
}

// NewLinuxLoginGenerator creates a new Linux login log generator
func NewLinuxLoginGenerator(hostname string) *LinuxLoginGenerator {
	return &LinuxLoginGenerator{
		hostname: hostname,
		users: []string{
			"root", "admin", "motadata", "ubuntu", "deploy",
			"service_account", "backup_user", "monitoring",
			"suspicious_user", "developer", "sysadmin",
		},
		processes: []string{
			"sshd", "sudo", "login", "gdm", "lightdm", "systemd-logind",
		},
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Name returns the generator name
func (g *LinuxLoginGenerator) Name() string {
	return "linux_login"
}

// Generate creates a new Linux login/logout log message
func (g *LinuxLoginGenerator) Generate() string {
	// Random selection
	user := g.users[g.rand.Intn(len(g.users))]
	process := g.processes[g.rand.Intn(len(g.processes))]
	pid := g.rand.Intn(65535) + 1
	uid := g.rand.Intn(1000)

	// Random priority (auth facility = 4, info severity = 6, so priority = 4*8+6 = 38)
	// Using realistic auth priorities
	priorities := []int{38, 86, 85, 84, 37}
	priority := priorities[g.rand.Intn(len(priorities))]

	// Random event type
	eventType := g.rand.Intn(100)

	var message string

	if eventType < 40 {
		// Login success event
		message = g.generateLoginSuccess(priority, process, pid, user, uid)
	} else if eventType < 60 {
		// Login failure event
		message = g.generateLoginFailure(priority, process, pid, user)
	} else if eventType < 80 {
		// Logout event
		message = g.generateLogout(priority, process, pid, user, uid)
	} else if eventType < 90 {
		// Sudo event
		message = g.generateSudo(priority, user, uid)
	} else {
		// Session event
		message = g.generateSession(priority, process, pid, user)
	}

	// Wrap in JSON format
	logEntry := map[string]string{
		"message": message,
	}

	jsonData, _ := json.Marshal(logEntry)
	return string(jsonData)
}

// generateLoginSuccess creates a login success message
func (g *LinuxLoginGenerator) generateLoginSuccess(priority int, process string, pid int, user string, uid int) string {
	templates := []string{
		"<%d> %s %s[%d]:  pam_unix(%s: session): session opened for user %s(uid=%d)",
		"<%d> %s %s[%d]:  Accepted publickey for %s from 192.168.1.%d port %d ssh2",
		"<%d> %s %s[%d]:  Accepted password for %s from 10.0.0.%d port %d ssh2",
		"<%d> %s %s[%d]: New session %d of user %s",
	}

	template := templates[g.rand.Intn(len(templates))]

	switch g.rand.Intn(4) {
	case 0:
		return fmt.Sprintf(template, priority, g.hostname, process, pid, process, user, uid)
	case 1:
		return fmt.Sprintf(templates[1], priority, g.hostname, process, pid, user, g.rand.Intn(255), 22000+g.rand.Intn(1000))
	case 2:
		return fmt.Sprintf(templates[2], priority, g.hostname, process, pid, user, g.rand.Intn(255), 22000+g.rand.Intn(1000))
	default:
		return fmt.Sprintf(templates[3], priority, g.hostname, process, pid, g.rand.Intn(1000), user)
	}
}

// generateLoginFailure creates a login failure message
func (g *LinuxLoginGenerator) generateLoginFailure(priority int, process string, pid int, user string) string {
	// Use error priority
	errorPriority := (priority/8)*8 + 3

	templates := []string{
		"<%d> %s %s[%d]: pam_unix(%s:auth): authentication failure; logname= uid=0 euid=0 tty=ssh ruser= rhost=192.168.1.%d user=%s",
		"<%d> %s %s[%d]:  Failed password for %s from 10.0.0.%d port %d ssh2",
		"<%d> %s %s[%d]: Invalid user %s from 172.16.0.%d port %d",
		"<%d> %s %s[%d]: Connection closed by authenticating user %s 192.168.1.%d port %d [preauth]",
	}

	template := templates[g.rand.Intn(len(templates))]
	ip := g.rand.Intn(255)
	port := 22000 + g.rand.Intn(1000)

	switch g.rand.Intn(4) {
	case 0:
		return fmt.Sprintf(template, errorPriority, g.hostname, process, pid, process, ip, user)
	default:
		return fmt.Sprintf(templates[g.rand.Intn(3)+1], errorPriority, g.hostname, process, pid, user, ip, port)
	}
}

// generateLogout creates a logout message
func (g *LinuxLoginGenerator) generateLogout(priority int, process string, pid int, user string, uid int) string {
	templates := []string{
		"<%d> %s %s[%d]: pam_unix(%s:session): session closed for user %s",
		"<%d> %s %s[%d]: Removed session %d",
		"<%d> %s %s[%d]: session closed for user %s(uid=%d)",
		"<%d> %s systemd-logind[%d]:  Session %d logged out.  Waiting for processes to exit.",
	}

	template := templates[g.rand.Intn(len(templates))]
	sessionID := g.rand.Intn(1000)

	switch g.rand.Intn(4) {
	case 0:
		return fmt.Sprintf(template, priority, g.hostname, process, pid, process, user)
	case 1:
		return fmt.Sprintf(templates[1], priority, g.hostname, process, pid, sessionID)
	case 2:
		return fmt.Sprintf(templates[2], priority, g.hostname, process, pid, user, uid)
	default:
		return fmt.Sprintf(templates[3], priority, g.hostname, pid, sessionID)
	}
}

// generateSudo creates a sudo event message
func (g *LinuxLoginGenerator) generateSudo(priority int, user string, uid int) string {
	commands := []string{
		"/bin/bash", "/usr/bin/apt update", "/usr/bin/systemctl restart nginx",
		"/usr/bin/cat /etc/shadow", "/usr/bin/vim /etc/passwd",
		"/usr/bin/docker ps", "/usr/bin/journalctl -xe",
	}

	command := commands[g.rand.Intn(len(commands))]
	targetUser := "root"

	templates := []string{
		"<%d> %s sudo:  pam_unix(sudo:session): session opened for user %s(uid=0) by %s(uid=%d)",
		"<%d> %s sudo: %s :  TTY=pts/%d ; PWD=/home/%s ; USER=%s ; COMMAND=%s",
	}

	if g.rand.Intn(2) == 0 {
		return fmt.Sprintf(templates[0], priority, g.hostname, targetUser, user, uid)
	}
	return fmt.Sprintf(templates[1], priority, g.hostname, user, g.rand.Intn(10), user, targetUser, command)
}

// generateSession creates a session event message
func (g *LinuxLoginGenerator) generateSession(priority int, process string, pid int, user string) string {
	templates := []string{
		"<%d> %s %s[%d]: New session c%d on seat seat0",
		"<%d> %s %s[%d]: Session %d created for user %s",
		"<%d> %s %s[%d]: Watching system buttons on /dev/input/event%d",
	}

	sessionID := g.rand.Intn(100)
	eventID := g.rand.Intn(10)

	switch g.rand.Intn(3) {
	case 0:
		return fmt.Sprintf(templates[0], priority, g.hostname, process, pid, sessionID)
	case 1:
		return fmt.Sprintf(templates[1], priority, g.hostname, process, pid, sessionID, user)
	default:
		return fmt.Sprintf(templates[2], priority, g.hostname, process, pid, eventID)
	}
}
