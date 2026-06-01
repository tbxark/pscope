package filter

import (
	"testing"

	"github.com/tbxark/portscope/pkg/portscope"
)

func fixture() []portscope.PortEntry {
	return []portscope.PortEntry{
		{
			Protocol:     portscope.ProtocolTCP,
			LocalAddress: "127.0.0.1",
			LocalPort:    5432,
			State:        portscope.StateListen,
			PID:          1001,
			ProcessName:  "postgres",
			User:         "easy",
			IsLoopback:   true,
		},
		{
			Protocol:     portscope.ProtocolTCP,
			LocalAddress: "0.0.0.0",
			LocalPort:    8080,
			State:        portscope.StateListen,
			PID:          1002,
			ProcessName:  "java",
			User:         "easy",
			IsExternal:   true,
		},
		{
			Protocol:     portscope.ProtocolUDP,
			LocalAddress: "0.0.0.0",
			LocalPort:    53,
			State:        portscope.StateUnknown,
			PID:          1003,
			ProcessName:  "dnsmasq",
			User:         "root",
			IsExternal:   true,
		},
		{
			Protocol:      portscope.ProtocolTCP,
			LocalAddress:  "127.0.0.1",
			LocalPort:     50074,
			RemoteAddress: "127.0.0.1",
			RemotePort:    443,
			State:         portscope.StateEstablished,
			PID:           1004,
			ProcessName:   "curl",
			User:          "easy",
			IsLoopback:    true,
		},
		{
			Protocol:     portscope.ProtocolTCP,
			LocalAddress: "0.0.0.0",
			LocalPort:    8081,
			State:        portscope.StateListen,
			PID:          1005,
			ProcessName:  "java",
			User:         "easy",
			IsExternal:   true,
			CommandLine:  []string{"java", "-jar", "app.jar"},
		},
		{
			Protocol:     portscope.ProtocolTCP,
			LocalAddress: "127.0.0.1",
			LocalPort:    3000,
			State:        portscope.StateListen,
			PID:          1006,
			ProcessName:  "node",
			User:         "easy",
			IsLoopback:   true,
		},
	}
}

func TestModeListeningDropsEstablishedKeepsUDP(t *testing.T) {
	out := Apply(fixture(), Options{Mode: ModeListening})
	if len(out) != 5 {
		t.Fatalf("expected 5 entries, got %d", len(out))
	}
	for _, e := range out {
		if e.State == portscope.StateEstablished {
			t.Fatalf("ESTABLISHED entry should be dropped")
		}
	}
	hasUDP := false
	for _, e := range out {
		if e.Protocol == portscope.ProtocolUDP {
			hasUDP = true
		}
	}
	if !hasUDP {
		t.Fatalf("UDP entry should remain")
	}
}

func TestModeAllKeepsEverything(t *testing.T) {
	in := fixture()
	out := Apply(in, Options{Mode: ModeAll})
	if len(out) != len(in) {
		t.Fatalf("ModeAll expected %d, got %d", len(in), len(out))
	}
}

func TestProtocolTCPFilter(t *testing.T) {
	out := Apply(fixture(), Options{Mode: ModeAll, Protocol: ProtoTCP})
	for _, e := range out {
		if e.Protocol != portscope.ProtocolTCP {
			t.Fatalf("expected only TCP, got %s", e.Protocol)
		}
	}
	if len(out) != 5 {
		t.Fatalf("expected 5 TCP entries, got %d", len(out))
	}
}

func TestProtocolUDPFilter(t *testing.T) {
	out := Apply(fixture(), Options{Mode: ModeAll, Protocol: ProtoUDP})
	if len(out) != 1 {
		t.Fatalf("expected 1 UDP entry, got %d", len(out))
	}
	if out[0].Protocol != portscope.ProtocolUDP {
		t.Fatalf("expected UDP, got %s", out[0].Protocol)
	}
}

func TestExposureLocalhost(t *testing.T) {
	out := Apply(fixture(), Options{Mode: ModeAll, Exposure: ExposureLocalhost})
	for _, e := range out {
		if !e.IsLoopback {
			t.Fatalf("expected loopback only, got %s", e.LocalAddress)
		}
	}
	if len(out) != 3 {
		t.Fatalf("expected 3 loopback entries, got %d", len(out))
	}
}

func TestExposureExternal(t *testing.T) {
	out := Apply(fixture(), Options{Mode: ModeAll, Exposure: ExposureExternal})
	for _, e := range out {
		if !e.IsExternal {
			t.Fatalf("expected external only, got %s", e.LocalAddress)
		}
	}
	if len(out) != 3 {
		t.Fatalf("expected 3 external entries, got %d", len(out))
	}
}

func TestPortFilter(t *testing.T) {
	out := Apply(fixture(), Options{Mode: ModeAll, Port: 3000})
	if len(out) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(out))
	}
	if out[0].LocalPort != 3000 {
		t.Fatalf("expected port 3000, got %d", out[0].LocalPort)
	}
}

func TestPIDFilter(t *testing.T) {
	out := Apply(fixture(), Options{Mode: ModeAll, PID: 1005})
	if len(out) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(out))
	}
	if out[0].PID != 1005 {
		t.Fatalf("expected PID 1005, got %d", out[0].PID)
	}
}

func TestOnlyCommon(t *testing.T) {
	common := CommonPortsSet([]int{3000, 5432})
	out := Apply(fixture(), Options{Mode: ModeAll, OnlyCommon: true, CommonPorts: common})
	if len(out) != 2 {
		t.Fatalf("expected 2 common entries, got %d", len(out))
	}
	gotPorts := map[int]bool{}
	for _, e := range out {
		gotPorts[e.LocalPort] = true
	}
	if !gotPorts[3000] || !gotPorts[5432] {
		t.Fatalf("expected ports 3000 and 5432, got %v", gotPorts)
	}
}

func TestQueryByProcessName(t *testing.T) {
	out := Apply(fixture(), Options{Mode: ModeAll, Query: "java"})
	if len(out) != 2 {
		t.Fatalf("expected 2 java entries, got %d", len(out))
	}
	for _, e := range out {
		if e.ProcessName != "java" {
			t.Fatalf("expected java, got %s", e.ProcessName)
		}
	}
}

func TestQueryByPort(t *testing.T) {
	out := Apply(fixture(), Options{Mode: ModeAll, Query: "5432"})
	if len(out) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(out))
	}
	if out[0].LocalPort != 5432 {
		t.Fatalf("expected port 5432, got %d", out[0].LocalPort)
	}
}

func TestQueryCaseInsensitive(t *testing.T) {
	out := Apply(fixture(), Options{Mode: ModeAll, Query: "JAVA"})
	if len(out) != 2 {
		t.Fatalf("expected 2 java entries via uppercase query, got %d", len(out))
	}
}

func TestEmptyOptionsReturnsInputUnchanged(t *testing.T) {
	in := fixture()
	out := Apply(in, Options{Mode: ModeAll})
	if len(out) != len(in) {
		t.Fatalf("expected same length, got %d vs %d", len(out), len(in))
	}
}

func TestApplyDoesNotMutateInput(t *testing.T) {
	in := fixture()
	original := make([]portscope.PortEntry, len(in))
	copy(original, in)
	_ = Apply(in, Options{Mode: ModeListening, Protocol: ProtoTCP, Query: "java"})
	if len(in) != len(original) {
		t.Fatalf("input slice length changed: %d vs %d", len(in), len(original))
	}
	for i := range in {
		if in[i].LocalPort != original[i].LocalPort || in[i].ProcessName != original[i].ProcessName || in[i].PID != original[i].PID {
			t.Fatalf("input mutated at index %d", i)
		}
	}
}
