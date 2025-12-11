package generators

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

// LinuxSyslogGenerator generates Linux syslog messages (kernel, cron, auth)
type LinuxSyslogGenerator struct {
	hostname string
	rand     *rand.Rand
}

// NewLinuxSyslogGenerator creates a new Linux syslog generator
func NewLinuxSyslogGenerator(hostname string) *LinuxSyslogGenerator {
	return &LinuxSyslogGenerator{
		hostname: hostname,
		rand:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Name returns the generator name
func (g *LinuxSyslogGenerator) Name() string {
	return "linux_syslog"
}

// Generate creates a new Linux syslog message
func (g *LinuxSyslogGenerator) Generate() string {
	// Random event category
	eventType := g.rand.Intn(100)

	var message string

	if eventType < 35 {
		// Kernel logs
		message = g.generateKernelLog()
	} else if eventType < 70 {
		// Cron logs
		message = g.generateCronLog()
	} else {
		// Auth/system logs
		message = g.generateAuthLog()
	}

	// Wrap in JSON format
	logEntry := map[string]string{
		"message": message,
	}

	jsonData, _ := json.Marshal(logEntry)
	return string(jsonData)
}

// generateKernelLog creates kernel log messages
func (g *LinuxSyslogGenerator) generateKernelLog() string {
	// Kernel facility = 0, various severities
	severities := []int{6, 5, 4, 3, 7} // info, notice, warning, error, debug
	severity := severities[g.rand.Intn(len(severities))]
	priority := severity // kernel facility is 0

	templates := []string{
		"<%d> %s kernel: [%d. %d] EXT4-fs (sda1): mounted filesystem with ordered data mode. Opts: (null)",
		"<%d> %s kernel: [%d. %d] NET:  Registered protocol family %d",
		"<%d> %s kernel: [%d. %d] CPU%d: Core temperature above threshold, cpu clock throttled",
		"<%d> %s kernel: [%d. %d] ata%d: SATA link up %d.%d Gbps (SStatus %d SControl %d)",
		"<%d> %s kernel: [%d.%d] usb %d-%d: new high-speed USB device number %d using xhci_hcd",
		"<%d> %s kernel:  [%d.%d] memory cgroup out of memory:  Kill process %d (%s)",
		"<%d> %s kernel: [%d.%d] TCP: request_sock_TCP:  Possible SYN flooding on port %d",
		"<%d> %s kernel: [%d.%d] audit: type=1400 audit(%d. %d: 1): apparmor=\"DENIED\"",
		"<%d> %s kernel: [%d.%d] device eth0 entered promiscuous mode",
		"<%d> %s kernel: [%d.%d] Out of memory:  Killed process %d (java) total-vm:%dkB",
	}

	template := templates[g.rand.Intn(len(templates))]
	uptime1 := g.rand.Intn(100000)
	uptime2 := g.rand.Intn(1000000)

	switch g.rand.Intn(10) {
	case 0:
		return fmt.Sprintf(template, priority, g.hostname, uptime1, uptime2)
	case 1:
		return fmt.Sprintf(templates[1], priority, g.hostname, uptime1, uptime2, g.rand.Intn(40))
	case 2:
		return fmt.Sprintf(templates[2], priority, g.hostname, uptime1, uptime2, g.rand.Intn(16))
	case 3:
		return fmt.Sprintf(templates[3], priority, g.hostname, uptime1, uptime2, g.rand.Intn(4)+1, 6, 0, 300, 300)
	case 4:
		return fmt.Sprintf(templates[4], priority, g.hostname, uptime1, uptime2, g.rand.Intn(4)+1, g.rand.Intn(8)+1, g.rand.Intn(20)+1)
	case 5:
		procs := []string{"java", "python", "node", "nginx", "mysql"}
		return fmt.Sprintf(templates[5], priority, g.hostname, uptime1, uptime2, g.rand.Intn(65535), procs[g.rand.Intn(len(procs))])
	case 6:
		return fmt.Sprintf(templates[6], priority, g.hostname, uptime1, uptime2, []int{80, 443, 8080, 3306}[g.rand.Intn(4)])
	case 7:
		return fmt.Sprintf(templates[7], priority, g.hostname, uptime1, uptime2, time.Now().Unix(), g.rand.Intn(1000))
	case 8:
		return fmt.Sprintf(templates[8], priority, g.hostname, uptime1, uptime2)
	default:
		return fmt.Sprintf(templates[9], priority, g.hostname, uptime1, uptime2, g.rand.Intn(65535), g.rand.Intn(10000000))
	}
}

// generateCronLog creates cron log messages
func (g *LinuxSyslogGenerator) generateCronLog() string {
	// Cron facility = 9, priority = 9*8 + severity
	severities := []int{6, 5} // info, notice
	severity := severities[g.rand.Intn(len(severities))]
	priority := 9*8 + severity

	users := []string{"root", "www-data", "backup", "monitoring", "cron"}
	user := users[g.rand.Intn(len(users))]

	commands := []string{
		"/usr/bin/find /tmp -mtime +7 -delete",
		"/usr/local/bin/backup.sh",
		"/usr/bin/logrotate /etc/logrotate.conf",
		"/opt/scripts/cleanup.sh",
		"/usr/bin/certbot renew --quiet",
		"/usr/sbin/ntpdate pool.ntp.org",
		"/usr/bin/rsync -avz /data /backup",
		"/usr/bin/php /var/www/html/artisan schedule:run",
		"/usr/local/bin/health_check.sh",
		"/bin/systemctl restart nginx",
	}
	command := commands[g.rand.Intn(len(commands))]

	pid := g.rand.Intn(65535) + 1

	templates := []string{
		"<%d> %s CRON[%d]: (%s) CMD (%s)",
		"<%d> %s CRON[%d]: (CRON) info (No MTA installed, discarding output)",
		"<%d> %s CRON[%d]: (%s) RELOAD (/var/spool/cron/crontabs/%s)",
		"<%d> %s CRON[%d]: (%s) END (%s)",
		"<%d> %s anacron[%d]: Job `%s' started",
		"<%d> %s anacron[%d]: Normal exit (%d jobs run)",
	}

	switch g.rand.Intn(6) {
	case 0:
		return fmt.Sprintf(templates[0], priority, g.hostname, pid, user, command)
	case 1:
		return fmt.Sprintf(templates[1], priority, g.hostname, pid)
	case 2:
		return fmt.Sprintf(templates[2], priority, g.hostname, pid, user, user)
	case 3:
		return fmt.Sprintf(templates[3], priority, g.hostname, pid, user, command)
	case 4:
		jobs := []string{"cron.daily", "cron. weekly", "cron.monthly"}
		return fmt.Sprintf(templates[4], priority, g.hostname, pid, jobs[g.rand.Intn(len(jobs))])
	default:
		return fmt.Sprintf(templates[5], priority, g.hostname, pid, g.rand.Intn(5)+1)
	}
}

// generateAuthLog creates auth log messages
func (g *LinuxSyslogGenerator) generateAuthLog() string {
	// Auth facility = 4, priority = 4*8 + severity
	severities := []int{6, 5, 4, 3} // info, notice, warning, error
	severity := severities[g.rand.Intn(len(severities))]
	priority := 4*8 + severity

	users := []string{"root", "admin", "ubuntu", "deploy", "service"}
	user := users[g.rand.Intn(len(users))]

	pid := g.rand.Intn(65535) + 1

	templates := []string{
		"<%d> %s systemd[1]: Started Session %d of user %s",
		"<%d> %s systemd[1]: Starting User Manager for UID %d.. .",
		"<%d> %s systemd-logind[%d]: New session %d of user %s",
		"<%d> %s polkitd[%d]:  Registered Authentication Agent for unix-process:%d",
		"<%d> %s dbus-daemon[%d]: [system] Successfully activated service 'org.freedesktop.%s'",
		"<%d> %s systemd[1]: Stopping User Manager for UID %d...",
		"<%d> %s kernel: audit:  type=1105 audit(1234567890.123: 456): pid=%d uid=0 auid=%d",
	}

	switch g.rand.Intn(7) {
	case 0:
		return fmt.Sprintf(templates[0], priority, g.hostname, g.rand.Intn(1000), user)
	case 1:
		return fmt.Sprintf(templates[1], priority, g.hostname, g.rand.Intn(65535))
	case 2:
		return fmt.Sprintf(templates[2], priority, g.hostname, pid, g.rand.Intn(1000), user)
	case 3:
		return fmt.Sprintf(templates[3], priority, g.hostname, pid, g.rand.Intn(65535))
	case 4:
		services := []string{"PolicyKit1", "hostname1", "timedate1", "login1"}
		return fmt.Sprintf(templates[4], priority, g.hostname, pid, services[g.rand.Intn(len(services))])
	case 5:
		return fmt.Sprintf(templates[5], priority, g.hostname, g.rand.Intn(65535))
	default:
		return fmt.Sprintf(templates[6], priority, g.hostname, pid, g.rand.Intn(1000))
	}
}
