package app

import (
	"time"

	"github.com/tbxark/pscope/pkg/pscope"
)

type scanStartedMsg struct{}

type scanFinishedMsg struct {
	Result pscope.ScanResult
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
