package filter

import (
	"testing"

	"github.com/tbxark/portscope/pkg/portscope"
)

func sortFixture() []portscope.PortEntry {
	return []portscope.PortEntry{
		{Protocol: portscope.ProtocolTCP, LocalAddress: "127.0.0.1", LocalPort: 8080, PID: 1002, ProcessName: "java", State: portscope.StateListen, User: "easy"},
		{Protocol: portscope.ProtocolUDP, LocalAddress: "0.0.0.0", LocalPort: 53, PID: 1003, ProcessName: "dnsmasq", State: portscope.StateUnknown, User: "root"},
		{Protocol: portscope.ProtocolTCP, LocalAddress: "127.0.0.1", LocalPort: 3000, PID: 1006, ProcessName: "node", State: portscope.StateListen, User: "easy"},
		{Protocol: portscope.ProtocolTCP, LocalAddress: "127.0.0.1", LocalPort: 5432, PID: 1001, ProcessName: "postgres", State: portscope.StateListen, User: "easy"},
	}
}

func TestSortPortAsc(t *testing.T) {
	in := sortFixture()
	Sort(in, SortPort, false)
	want := []int{53, 3000, 5432, 8080}
	for i, p := range want {
		if in[i].LocalPort != p {
			t.Fatalf("at %d expected %d got %d", i, p, in[i].LocalPort)
		}
	}
}

func TestSortPortDesc(t *testing.T) {
	in := sortFixture()
	Sort(in, SortPort, true)
	want := []int{8080, 5432, 3000, 53}
	for i, p := range want {
		if in[i].LocalPort != p {
			t.Fatalf("at %d expected %d got %d", i, p, in[i].LocalPort)
		}
	}
}

func TestSortProcessAsc(t *testing.T) {
	in := sortFixture()
	Sort(in, SortProcess, false)
	want := []string{"dnsmasq", "java", "node", "postgres"}
	for i, p := range want {
		if in[i].ProcessName != p {
			t.Fatalf("at %d expected %s got %s", i, p, in[i].ProcessName)
		}
	}
}

func TestSortPIDDesc(t *testing.T) {
	in := sortFixture()
	Sort(in, SortPID, true)
	want := []int{1006, 1003, 1002, 1001}
	for i, p := range want {
		if in[i].PID != p {
			t.Fatalf("at %d expected %d got %d", i, p, in[i].PID)
		}
	}
}

func TestParseSortFieldValid(t *testing.T) {
	cases := map[string]SortField{
		"port":    SortPort,
		"PID":     SortPID,
		"Process": SortProcess,
		"proto":   SortProto,
		"address": SortAddress,
		"user":    SortUser,
		"STATE":   SortState,
	}
	for in, want := range cases {
		got, err := ParseSortField(in)
		if err != nil {
			t.Fatalf("ParseSortField(%q) returned error: %v", in, err)
		}
		if got != want {
			t.Fatalf("ParseSortField(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestParseSortFieldInvalid(t *testing.T) {
	if _, err := ParseSortField("bogus"); err == nil {
		t.Fatalf("expected error for invalid sort field")
	}
}
