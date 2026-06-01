package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tbxark/portscope/pkg/portscope"
)

func TestEffectiveScanOptions(t *testing.T) {
	tests := []struct {
		name        string
		listen, all bool
		proto       string
		wantListen  bool
		wantAll     bool
		wantTCP     bool
		wantUDP     bool
	}{
		{
			name:       "default",
			listen:     false,
			all:        false,
			proto:      "",
			wantListen: true,
			wantAll:    false,
			wantTCP:    true,
			wantUDP:    true,
		},
		{
			name:       "listen only",
			listen:     true,
			all:        false,
			proto:      "",
			wantListen: true,
			wantAll:    false,
			wantTCP:    true,
			wantUDP:    true,
		},
		{
			name:       "all overrides listen",
			listen:     true,
			all:        true,
			proto:      "",
			wantListen: false,
			wantAll:    true,
			wantTCP:    true,
			wantUDP:    true,
		},
		{
			name:       "all only",
			listen:     false,
			all:        true,
			proto:      "",
			wantListen: false,
			wantAll:    true,
			wantTCP:    true,
			wantUDP:    true,
		},
		{
			name:       "proto tcp",
			listen:     false,
			all:        false,
			proto:      "tcp",
			wantListen: true,
			wantAll:    false,
			wantTCP:    true,
			wantUDP:    false,
		},
		{
			name:       "proto udp",
			listen:     false,
			all:        false,
			proto:      "udp",
			wantListen: true,
			wantAll:    false,
			wantTCP:    false,
			wantUDP:    true,
		},
		{
			name:       "proto empty includes both",
			listen:     false,
			all:        false,
			proto:      "",
			wantListen: true,
			wantAll:    false,
			wantTCP:    true,
			wantUDP:    true,
		},
		{
			name:       "proto case-insensitive",
			listen:     true,
			all:        false,
			proto:      "TCP",
			wantListen: true,
			wantAll:    false,
			wantTCP:    true,
			wantUDP:    false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotListen, gotAll, gotTCP, gotUDP := effectiveScanOptions(tc.listen, tc.all, tc.proto)
			if gotListen != tc.wantListen {
				t.Errorf("modeListen: got %v want %v", gotListen, tc.wantListen)
			}
			if gotAll != tc.wantAll {
				t.Errorf("modeAll: got %v want %v", gotAll, tc.wantAll)
			}
			if gotTCP != tc.wantTCP {
				t.Errorf("includeTCP: got %v want %v", gotTCP, tc.wantTCP)
			}
			if gotUDP != tc.wantUDP {
				t.Errorf("includeUDP: got %v want %v", gotUDP, tc.wantUDP)
			}
		})
	}
}

func TestRenderTable(t *testing.T) {
	entries := []portscope.PortEntry{
		{
			Protocol:     portscope.ProtocolTCP,
			LocalAddress: "127.0.0.1",
			LocalPort:    5432,
			State:        portscope.StateListen,
			PID:          12345,
			ProcessName:  "postgres",
			User:         "easy",
			WorkingDir:   "/var/lib/postgres",
		},
		{
			Protocol:     portscope.ProtocolTCP,
			LocalAddress: "127.0.0.1",
			LocalPort:    50074,
			State:        portscope.StateListen,
			PID:          73468,
			ProcessName:  "java",
			User:         "easy",
			WorkingDir:   "/Users/easy/.gradle",
		},
	}

	var buf bytes.Buffer
	renderTable(&buf, entries)
	out := buf.String()

	wantContains := []string{
		"PORT", "PROTO", "STATE", "PID", "PROCESS", "USER", "ADDRESS", "DIR",
		"5432", "postgres", "50074", "java", "127.0.0.1", "/var/lib/postgres", "/Users/easy/.gradle",
		"TCP", "LISTEN", "12345", "73468", "easy",
	}
	for _, s := range wantContains {
		if !strings.Contains(out, s) {
			t.Errorf("renderTable output missing %q\noutput:\n%s", s, out)
		}
	}
}

func TestRenderTableEmpty(t *testing.T) {
	var buf bytes.Buffer
	renderTable(&buf, nil)
	out := buf.String()
	if !strings.Contains(out, "PORT") {
		t.Errorf("expected header even when empty, got %q", out)
	}
}
