package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefault(t *testing.T) {
	c := Default()
	if c.RefreshInterval != 2*time.Second {
		t.Errorf("RefreshInterval = %v, want 2s", c.RefreshInterval)
	}
	if c.DefaultMode != "listening" {
		t.Errorf("DefaultMode = %q, want listening", c.DefaultMode)
	}
	if c.DefaultSort != "port" {
		t.Errorf("DefaultSort = %q, want port", c.DefaultSort)
	}
	if !c.ConfirmKill {
		t.Error("ConfirmKill should default to true")
	}
	if c.KillSignal != "TERM" {
		t.Errorf("KillSignal = %q, want TERM", c.KillSignal)
	}
	if len(c.CommonPorts) == 0 {
		t.Error("CommonPorts should not be empty")
	}
	if !c.Columns.Port || !c.Columns.Proto || !c.Columns.State {
		t.Error("default columns Port/Proto/State should be true")
	}
	if c.Columns.Executable || c.Columns.Command {
		t.Error("default Executable/Command should be false")
	}
	if c.Theme.Border != "rounded" {
		t.Errorf("Theme.Border = %q, want rounded", c.Theme.Border)
	}
}

func TestLoadFromMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does_not_exist.toml")
	c, err := LoadFrom(path)
	if err != nil {
		t.Fatalf("LoadFrom missing file: unexpected error %v", err)
	}
	if c.RefreshInterval != 2*time.Second {
		t.Errorf("expected defaults, got %+v", c)
	}
}

func TestLoadFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	contents := `refresh_interval = "5s"
default_mode = "all"
default_sort = "pid"
default_desc = true
show_established = true
confirm_kill = false
kill_signal = "KILL"
common_ports = [22, 80, 443]
[columns]
port = false
proto = true
state = false
process = true
pid = false
address = true
user = false
directory = true
executable = true
command = true
[theme]
border = "thick"
compact = true
`
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write tmp config: %v", err)
	}

	c, err := LoadFrom(path)
	if err != nil {
		t.Fatalf("LoadFrom: %v", err)
	}
	if c.RefreshInterval != 5*time.Second {
		t.Errorf("RefreshInterval = %v, want 5s", c.RefreshInterval)
	}
	if c.DefaultMode != "all" {
		t.Errorf("DefaultMode = %q, want all", c.DefaultMode)
	}
	if c.DefaultSort != "pid" {
		t.Errorf("DefaultSort = %q, want pid", c.DefaultSort)
	}
	if !c.DefaultDesc {
		t.Error("DefaultDesc should be true")
	}
	if !c.ShowEstablished {
		t.Error("ShowEstablished should be true")
	}
	if c.ConfirmKill {
		t.Error("ConfirmKill should be false")
	}
	if c.KillSignal != "KILL" {
		t.Errorf("KillSignal = %q, want KILL", c.KillSignal)
	}
	if len(c.CommonPorts) != 3 || c.CommonPorts[0] != 22 {
		t.Errorf("CommonPorts = %v", c.CommonPorts)
	}
	if c.Columns.Port || !c.Columns.Executable || !c.Columns.Command {
		t.Errorf("columns mismatch: %+v", c.Columns)
	}
	if c.Theme.Border != "thick" || !c.Theme.Compact {
		t.Errorf("theme mismatch: %+v", c.Theme)
	}
}
