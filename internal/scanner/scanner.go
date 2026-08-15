package scanner

import (
	"context"
	"errors"
	"runtime"
	"time"

	"github.com/tbxark/pscope/pkg/pscope"
)

type ScanOptions struct {
	IncludeTCP       bool
	IncludeUDP       bool
	IncludeListening bool
	IncludeAllStates bool
	ResolveProcess   bool
	ResolveCWD       bool
	Timeout          time.Duration
}

type Scanner interface {
	Scan(ctx context.Context, opts ScanOptions) (pscope.ScanResult, error)
}

func NewScanner() Scanner {
	switch runtime.GOOS {
	case "darwin":
		return newDarwinScanner()
	case "linux":
		return newLinuxScanner()
	default:
		return newUnsupportedScanner()
	}
}

type unsupportedScanner struct{}

func newUnsupportedScanner() Scanner {
	return &unsupportedScanner{}
}

func (s *unsupportedScanner) Scan(ctx context.Context, opts ScanOptions) (pscope.ScanResult, error) {
	return pscope.ScanResult{}, errors.New("unsupported platform: " + runtime.GOOS)
}

// applyDefaultTimeout returns 2s when the caller didn't set a timeout (SPEC 20.2).
func applyDefaultTimeout(t time.Duration) time.Duration {
	if t <= 0 {
		return 2 * time.Second
	}
	return t
}

// filterEntries applies protocol and state filters from ScanOptions.
// SPEC 13.1: UDP has no LISTEN state; treat all UDP endpoints as listenable.
func filterEntries(entries []pscope.PortEntry, opts ScanOptions) []pscope.PortEntry {
	out := entries[:0]
	for _, e := range entries {
		if e.Protocol == pscope.ProtocolTCP && !opts.IncludeTCP {
			continue
		}
		if e.Protocol == pscope.ProtocolUDP && !opts.IncludeUDP {
			continue
		}
		if opts.IncludeListening && !opts.IncludeAllStates {
			if e.Protocol == pscope.ProtocolTCP && e.State != pscope.StateListen {
				continue
			}
		}
		out = append(out, e)
	}
	return out
}
