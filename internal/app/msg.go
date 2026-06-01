package app

import (
	"time"

	"github.com/tbxark/portscope/pkg/portscope"
)

type scanStartedMsg struct{}

type scanFinishedMsg struct {
	Result portscope.ScanResult
}

type scanFailedMsg struct {
	Err error
}

type tickMsg time.Time

type killFinishedMsg struct {
	PID int
	Err error
}

type copyFinishedMsg struct {
	Value string
	Err   error
}

type statusClearMsg struct{}
