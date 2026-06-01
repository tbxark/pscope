package portscope

import "testing"

func TestClassifyAddress(t *testing.T) {
	tests := []struct {
		addr             string
		wantLoopback     bool
		wantExternal     bool
	}{
		{"127.0.0.1", true, false},
		{"::1", true, false},
		{"localhost", true, false},
		{"0.0.0.0", false, true},
		{"::", false, true},
		{"8.8.8.8", false, true},
		{"192.168.1.5", false, true},
		{"", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.addr, func(t *testing.T) {
			gotLoopback, gotExternal := ClassifyAddress(tc.addr)
			if gotLoopback != tc.wantLoopback || gotExternal != tc.wantExternal {
				t.Fatalf("ClassifyAddress(%q) = (%v, %v), want (%v, %v)",
					tc.addr, gotLoopback, gotExternal, tc.wantLoopback, tc.wantExternal)
			}
		})
	}
}

func TestPortEntrySummary(t *testing.T) {
	p := PortEntry{
		Protocol:     ProtocolTCP,
		LocalAddress: "127.0.0.1",
		LocalPort:    50074,
		State:        StateListen,
		PID:          73468,
		ProcessName:  "java",
	}
	got := p.Summary()
	want := "tcp 127.0.0.1:50074 LISTEN pid=73468 java"
	if got != want {
		t.Fatalf("Summary() = %q, want %q", got, want)
	}
}
