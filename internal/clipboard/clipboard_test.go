package clipboard

import (
	"errors"
	"testing"

	"github.com/tbxark/portscope/pkg/portscope"
)

func withFakeWriter(t *testing.T, fn func(string) error) {
	t.Helper()
	orig := writer
	writer = fn
	t.Cleanup(func() { writer = orig })
}

func TestCopyPID(t *testing.T) {
	var got string
	withFakeWriter(t, func(v string) error {
		got = v
		return nil
	})
	if err := CopyPID(123); err != nil {
		t.Fatalf("CopyPID returned error: %v", err)
	}
	if got != "123" {
		t.Errorf("got %q, want %q", got, "123")
	}
}

func TestCopyPort(t *testing.T) {
	var got string
	withFakeWriter(t, func(v string) error {
		got = v
		return nil
	})
	if err := CopyPort(8080); err != nil {
		t.Fatalf("CopyPort returned error: %v", err)
	}
	if got != "8080" {
		t.Errorf("got %q, want %q", got, "8080")
	}
}

func TestCopyPath(t *testing.T) {
	var got string
	withFakeWriter(t, func(v string) error {
		got = v
		return nil
	})
	if err := CopyPath("/tmp/x"); err != nil {
		t.Fatalf("CopyPath returned error: %v", err)
	}
	if got != "/tmp/x" {
		t.Errorf("got %q, want %q", got, "/tmp/x")
	}
}

func TestCopyEntrySummary(t *testing.T) {
	entry := portscope.PortEntry{
		Protocol:     portscope.ProtocolTCP,
		LocalAddress: "127.0.0.1",
		LocalPort:    8080,
		State:        portscope.StateListen,
		PID:          1234,
		ProcessName:  "java",
	}
	var got string
	withFakeWriter(t, func(v string) error {
		got = v
		return nil
	})
	if err := CopyEntrySummary(entry); err != nil {
		t.Fatalf("CopyEntrySummary returned error: %v", err)
	}
	if got != entry.Summary() {
		t.Errorf("got %q, want %q", got, entry.Summary())
	}
}

func TestCopyPropagatesError(t *testing.T) {
	sentinel := errors.New("boom")
	withFakeWriter(t, func(string) error { return sentinel })
	err := Copy("anything")
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error, got %v", err)
	}
}

func TestCopyWrapsUnavailable(t *testing.T) {
	withFakeWriter(t, func(string) error {
		return errors.New("No clipboard utilities available, please install one.")
	})
	err := Copy("x")
	if err == nil {
		t.Fatal("expected error")
	}
	if got := err.Error(); got == "" || got[:len("clipboard unavailable")] != "clipboard unavailable" {
		t.Errorf("expected wrapped error prefix, got %q", got)
	}
}
