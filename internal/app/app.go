package app

import (
	"os"
	"os/user"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
)

func Run(opts Options) error {
	p := tea.NewProgram(New(opts), tea.WithAltScreen(), tea.WithMouseCellMotion())
	_, err := p.Run()
	return err
}

func signalName(sig os.Signal) string {
	if sig == nil {
		return "TERM"
	}
	switch sig {
	case syscall.SIGTERM:
		return "TERM"
	case syscall.SIGKILL:
		return "KILL"
	case syscall.SIGINT:
		return "INT"
	case syscall.SIGHUP:
		return "HUP"
	case syscall.SIGQUIT:
		return "QUIT"
	}
	return sig.String()
}

var cachedUser string

func currentUser() string {
	if cachedUser != "" {
		return cachedUser
	}
	if u, err := user.Current(); err == nil {
		cachedUser = u.Username
	}
	return cachedUser
}
