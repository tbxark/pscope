package kill

import (
	"fmt"
	"os"
	"strings"
	"syscall"
)

func Signal(name string) (os.Signal, error) {
	n := strings.ToUpper(strings.TrimSpace(name))
	n = strings.TrimPrefix(n, "SIG")
	switch n {
	case "TERM":
		return syscall.SIGTERM, nil
	case "KILL":
		return syscall.SIGKILL, nil
	case "INT":
		return syscall.SIGINT, nil
	case "HUP":
		return syscall.SIGHUP, nil
	case "QUIT":
		return syscall.SIGQUIT, nil
	default:
		return nil, fmt.Errorf("unknown signal: %q", name)
	}
}

func Kill(pid int, sig os.Signal) error {
	if pid <= 0 {
		return fmt.Errorf("kill pid %d: invalid pid", pid)
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("kill pid %d: %w", pid, err)
	}
	if err := proc.Signal(sig); err != nil {
		return fmt.Errorf("kill pid %d: %w", pid, err)
	}
	return nil
}

func DefaultSignal() os.Signal {
	return syscall.SIGTERM
}
