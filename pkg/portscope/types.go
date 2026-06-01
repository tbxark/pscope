package portscope

import (
	"fmt"
	"net"
	"strings"
	"time"
)

type Protocol string

const (
	ProtocolTCP Protocol = "tcp"
	ProtocolUDP Protocol = "udp"
)

type ConnState string

const (
	StateListen      ConnState = "LISTEN"
	StateEstablished ConnState = "ESTABLISHED"
	StateCloseWait   ConnState = "CLOSE_WAIT"
	StateTimeWait    ConnState = "TIME_WAIT"
	StateUnknown     ConnState = "UNKNOWN"
)

type DataSource string

const (
	SourceLSOF    DataSource = "lsof"
	SourceSS      DataSource = "ss"
	SourceNetstat DataSource = "netstat"
	SourceProc    DataSource = "proc"
	SourcePS      DataSource = "ps"
	SourceUnknown DataSource = "unknown"
)

type PortEntry struct {
	ID              string     `json:"-"`
	Protocol        Protocol   `json:"protocol"`
	LocalAddress    string     `json:"local_address"`
	LocalPort       int        `json:"local_port"`
	RemoteAddress   string     `json:"remote_address,omitempty"`
	RemotePort      int        `json:"remote_port,omitempty"`
	State           ConnState  `json:"state"`
	PID             int        `json:"pid"`
	ProcessName     string     `json:"process_name"`
	ExecutablePath  string     `json:"executable_path,omitempty"`
	WorkingDir      string     `json:"working_dir,omitempty"`
	User            string     `json:"user"`
	CommandLine     []string   `json:"command_line,omitempty"`
	StartTime       time.Time  `json:"start_time,omitempty"`
	Source          DataSource `json:"source"`
	IsLoopback      bool       `json:"is_loopback"`
	IsExternal      bool       `json:"is_external"`
	IsSystemProcess bool       `json:"is_system_process"`
	PermissionHint  string     `json:"permission_hint,omitempty"`
}

func (p PortEntry) Summary() string {
	return fmt.Sprintf("%s %s:%d %s pid=%d %s",
		p.Protocol, p.LocalAddress, p.LocalPort, p.State, p.PID, p.ProcessName)
}

type ProcessInfo struct {
	PID            int               `json:"pid"`
	PPID           int               `json:"ppid"`
	Name           string            `json:"name"`
	User           string            `json:"user"`
	ExecutablePath string            `json:"executable_path"`
	WorkingDir     string            `json:"working_dir"`
	CommandLine    []string          `json:"command_line"`
	Environment    map[string]string `json:"environment,omitempty"`
	StartTime      time.Time         `json:"start_time"`
}

type ScanError struct {
	PID int    `json:"pid"`
	Op  string `json:"op"`
	Err string `json:"err"`
}

type ScanResult struct {
	Entries    []PortEntry `json:"entries"`
	ScannedAt  time.Time   `json:"scanned_at"`
	Duration   time.Duration `json:"-"`
	DurationMS int64       `json:"duration_ms"`
	Warnings   []string    `json:"warnings"`
	Errors     []ScanError `json:"errors,omitempty"`
}

func ClassifyAddress(addr string) (isLoopback, isExternal bool) {
	a := strings.TrimSpace(addr)
	if a == "" {
		return false, false
	}
	switch strings.ToLower(a) {
	case "127.0.0.1", "::1", "localhost":
		return true, false
	case "0.0.0.0", "::":
		return false, true
	}
	ip := net.ParseIP(a)
	if ip == nil {
		return false, false
	}
	if ip.IsLoopback() {
		return true, false
	}
	return false, true
}
