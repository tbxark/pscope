package app

import (
	"context"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tbxark/portscope/internal/clipboard"
	"github.com/tbxark/portscope/internal/kill"
	"github.com/tbxark/portscope/internal/scanner"
)

func scanCmd(s scanner.Scanner, opts scanner.ScanOptions) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		res, err := s.Scan(ctx, opts)
		if err != nil {
			return scanFailedMsg{Err: err}
		}
		return scanFinishedMsg{Result: res}
	}
}

func tickCmd(interval time.Duration) tea.Cmd {
	if interval <= 0 {
		return nil
	}
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func killCmd(pid int, sig os.Signal) tea.Cmd {
	return func() tea.Msg {
		err := kill.Kill(pid, sig)
		return killFinishedMsg{PID: pid, Err: err}
	}
}

func copyCmd(value string) tea.Cmd {
	return func() tea.Msg {
		err := clipboard.Copy(value)
		return copyFinishedMsg{Value: value, Err: err}
	}
}

func clearStatusCmd(after time.Duration) tea.Cmd {
	return tea.Tick(after, func(_ time.Time) tea.Msg {
		return statusClearMsg{}
	})
}
