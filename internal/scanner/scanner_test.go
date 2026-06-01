package scanner

import (
	"testing"

	"github.com/tbxark/portscope/pkg/portscope"
)

func TestSplitAddrPort(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantHost string
		wantPort int
		wantErr  bool
	}{
		{"wildcard v4", "*:80", "0.0.0.0", 80, false},
		{"ipv6 wildcard", "[::]:443", "::", 443, false},
		{"ipv4", "127.0.0.1:5432", "127.0.0.1", 5432, false},
		{"ipv6 mapped", "[::ffff:127.0.0.1]:8080", "::ffff:127.0.0.1", 8080, false},
		{"empty", "", "", 0, true},
		{"no port", "127.0.0.1", "", 0, true},
		{"malformed ipv6", "[::1:80", "", 0, true},
		{"invalid port", "127.0.0.1:abc", "", 0, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			host, port, err := splitAddrPort(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got host=%q port=%d", host, port)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if host != tc.wantHost {
				t.Errorf("host: got %q want %q", host, tc.wantHost)
			}
			if port != tc.wantPort {
				t.Errorf("port: got %d want %d", port, tc.wantPort)
			}
		})
	}
}

// sample from `lsof -nP -iTCP -iUDP -FpcuLnPTt`
const lsofSample = `p1001
cmyserver
Lalice
u501
f10
tIPv4
PTCP
n*:8080
TST=LISTEN
f11
tIPv4
PTCP
n127.0.0.1:54321->127.0.0.1:5432
TST=ESTABLISHED
p2002
cdnsproxy
Lbob
u502
f7
tIPv6
PUDP
n*:53
`

func TestParseLSOFFieldOutput(t *testing.T) {
	entries, err := parseLSOFFieldOutput(lsofSample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d: %+v", len(entries), entries)
	}

	listen := entries[0]
	if listen.PID != 1001 || listen.ProcessName != "myserver" || listen.User != "alice" {
		t.Errorf("listen process metadata wrong: %+v", listen)
	}
	if listen.Protocol != portscope.ProtocolTCP {
		t.Errorf("listen protocol got %q want tcp", listen.Protocol)
	}
	if listen.State != portscope.StateListen {
		t.Errorf("listen state got %q want LISTEN", listen.State)
	}
	if listen.LocalAddress != "0.0.0.0" || listen.LocalPort != 8080 {
		t.Errorf("listen local got %s:%d want 0.0.0.0:8080", listen.LocalAddress, listen.LocalPort)
	}
	if listen.Source != portscope.SourceLSOF {
		t.Errorf("source got %q want lsof", listen.Source)
	}

	estab := entries[1]
	if estab.State != portscope.StateEstablished {
		t.Errorf("estab state got %q", estab.State)
	}
	if estab.LocalPort != 54321 || estab.RemotePort != 5432 {
		t.Errorf("estab ports got %d->%d", estab.LocalPort, estab.RemotePort)
	}
	if estab.RemoteAddress != "127.0.0.1" {
		t.Errorf("estab remote addr got %q", estab.RemoteAddress)
	}

	udp := entries[2]
	if udp.PID != 2002 || udp.ProcessName != "dnsproxy" {
		t.Errorf("udp process metadata wrong: %+v", udp)
	}
	if udp.Protocol != portscope.ProtocolUDP {
		t.Errorf("udp protocol got %q", udp.Protocol)
	}
	if udp.State != portscope.StateUnknown {
		t.Errorf("udp state got %q want UNKNOWN", udp.State)
	}
	if udp.LocalPort != 53 {
		t.Errorf("udp port got %d", udp.LocalPort)
	}
}

func TestParseLSOFFieldOutputEmpty(t *testing.T) {
	entries, err := parseLSOFFieldOutput("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected empty slice, got %d", len(entries))
	}
}

// sample from `ss -tuanpH`
const ssSample = `tcp   LISTEN 0      128    0.0.0.0:22         0.0.0.0:*      users:(("sshd",pid=900,fd=3))
tcp   LISTEN 0      128       [::]:22            [::]:*         users:(("sshd",pid=900,fd=4))
udp   UNCONN 0      0      0.0.0.0:68         0.0.0.0:*      users:(("dhclient",pid=512,fd=6))
tcp   ESTAB  0      0      192.168.1.10:54321 1.2.3.4:443    users:(("curl",pid=12345,fd=5))
tcp   LISTEN 0      128    127.0.0.1:5432     0.0.0.0:*
`

func TestParseSSOutput(t *testing.T) {
	entries, err := parseSSOutput(ssSample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 5 {
		t.Fatalf("expected 5 entries, got %d: %+v", len(entries), entries)
	}

	v4Listen := entries[0]
	if v4Listen.Protocol != portscope.ProtocolTCP || v4Listen.State != portscope.StateListen {
		t.Errorf("v4 listen wrong: %+v", v4Listen)
	}
	if v4Listen.LocalAddress != "0.0.0.0" || v4Listen.LocalPort != 22 {
		t.Errorf("v4 listen addr got %s:%d", v4Listen.LocalAddress, v4Listen.LocalPort)
	}
	if v4Listen.PID != 900 || v4Listen.ProcessName != "sshd" {
		t.Errorf("v4 listen process got pid=%d name=%q", v4Listen.PID, v4Listen.ProcessName)
	}
	if v4Listen.Source != portscope.SourceSS {
		t.Errorf("source got %q want ss", v4Listen.Source)
	}

	v6Listen := entries[1]
	if v6Listen.LocalAddress != "::" || v6Listen.LocalPort != 22 {
		t.Errorf("v6 listen addr got %s:%d", v6Listen.LocalAddress, v6Listen.LocalPort)
	}

	udp := entries[2]
	if udp.Protocol != portscope.ProtocolUDP {
		t.Errorf("udp protocol got %q", udp.Protocol)
	}
	if udp.State != portscope.StateUnknown {
		t.Errorf("udp state got %q want UNKNOWN", udp.State)
	}
	if udp.ProcessName != "dhclient" {
		t.Errorf("udp process name got %q", udp.ProcessName)
	}

	estab := entries[3]
	if estab.State != portscope.StateEstablished {
		t.Errorf("estab state got %q", estab.State)
	}
	if estab.RemoteAddress != "1.2.3.4" || estab.RemotePort != 443 {
		t.Errorf("estab peer got %s:%d", estab.RemoteAddress, estab.RemotePort)
	}
	if estab.PID != 12345 || estab.ProcessName != "curl" {
		t.Errorf("estab process got pid=%d name=%q", estab.PID, estab.ProcessName)
	}

	noProc := entries[4]
	if noProc.PID != 0 || noProc.ProcessName != "" {
		t.Errorf("no-process row should have empty pid/name: %+v", noProc)
	}
}

func TestParseSSOutputEmpty(t *testing.T) {
	entries, err := parseSSOutput("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected empty slice, got %d", len(entries))
	}
}
