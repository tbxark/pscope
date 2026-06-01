package kill

import (
	"syscall"
	"testing"
)

func TestSignal(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want syscall.Signal
	}{
		{"term lower", "term", syscall.SIGTERM},
		{"SIGTERM", "SIGTERM", syscall.SIGTERM},
		{"TERM upper", "TERM", syscall.SIGTERM},
		{"KILL", "KILL", syscall.SIGKILL},
		{"sigkill", "sigkill", syscall.SIGKILL},
		{"INT", "INT", syscall.SIGINT},
		{"sigint", "sigint", syscall.SIGINT},
		{"hup", "hup", syscall.SIGHUP},
		{"SIGHUP", "SIGHUP", syscall.SIGHUP},
		{"quit", "quit", syscall.SIGQUIT},
		{"SIGQUIT", "SIGQUIT", syscall.SIGQUIT},
		{"padded", "  TERM  ", syscall.SIGTERM},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Signal(tc.in)
			if err != nil {
				t.Fatalf("Signal(%q) returned error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("Signal(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestSignalInvalid(t *testing.T) {
	if _, err := Signal("NOPE"); err == nil {
		t.Error("expected error for unknown signal")
	}
	if _, err := Signal(""); err == nil {
		t.Error("expected error for empty signal")
	}
}

func TestKillInvalidPID(t *testing.T) {
	if err := Kill(0, syscall.SIGTERM); err == nil {
		t.Error("expected error for pid 0")
	}
	if err := Kill(-1, syscall.SIGTERM); err == nil {
		t.Error("expected error for pid -1")
	}
}

func TestDefaultSignal(t *testing.T) {
	if DefaultSignal() != syscall.SIGTERM {
		t.Errorf("DefaultSignal() = %v, want SIGTERM", DefaultSignal())
	}
}
