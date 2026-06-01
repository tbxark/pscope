//go:build darwin

package scanner

import (
	"context"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tbxark/portscope/pkg/portscope"
)

type darwinScanner struct{}

func newDarwinScanner() Scanner {
	return &darwinScanner{}
}

func (s *darwinScanner) Scan(ctx context.Context, opts ScanOptions) (portscope.ScanResult, error) {
	start := time.Now()
	result := portscope.ScanResult{ScannedAt: start}

	cmdCtx, cancel := context.WithTimeout(ctx, applyDefaultTimeout(opts.Timeout))
	defer cancel()

	// -F pcuLnPTt = field-mode output with codes we parse in parser_lsof.go.
	out, err := exec.CommandContext(cmdCtx, "lsof", "-nP", "-iTCP", "-iUDP", "-FpcuLnPTt").Output()
	if err != nil {
		// lsof exits non-zero when no matching files are found; still try to parse stdout.
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || len(out) == 0 {
			return result, err
		}
	}

	entries, err := parseLSOFFieldOutput(string(out))
	if err != nil {
		return result, err
	}

	entries = filterEntries(entries, opts)

	for i := range entries {
		entries[i].IsLoopback, entries[i].IsExternal = portscope.ClassifyAddress(entries[i].LocalAddress)
	}

	if opts.ResolveProcess || opts.ResolveCWD {
		resolveProcessesDarwin(ctx, entries, opts, &result)
	}

	end := time.Now()
	result.Entries = entries
	result.Duration = end.Sub(start)
	result.DurationMS = result.Duration.Milliseconds()
	return result, nil
}

func resolveProcessesDarwin(ctx context.Context, entries []portscope.PortEntry, opts ScanOptions, result *portscope.ScanResult) {
	pids := make(map[int]struct{})
	for _, e := range entries {
		if e.PID > 0 {
			pids[e.PID] = struct{}{}
		}
	}
	if len(pids) == 0 {
		return
	}

	type procDetails struct {
		exe string
		cwd string
		cmd []string
	}

	var (
		mu      sync.Mutex
		details = make(map[int]procDetails, len(pids))
		errs    []portscope.ScanError
	)

	sem := make(chan struct{}, 8) // SPEC 20.3 caps detail resolution concurrency.
	var wg sync.WaitGroup

	for pid := range pids {
		pid := pid
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			d := procDetails{}
			if opts.ResolveProcess {
				if exe, err := psComm(ctx, pid); err == nil {
					d.exe = exe
				} else {
					mu.Lock()
					errs = append(errs, portscope.ScanError{PID: pid, Op: "ps comm", Err: err.Error()})
					mu.Unlock()
				}
				if cmd, err := psCommand(ctx, pid); err == nil {
					d.cmd = cmd
				} else {
					mu.Lock()
					errs = append(errs, portscope.ScanError{PID: pid, Op: "ps command", Err: err.Error()})
					mu.Unlock()
				}
			}
			if opts.ResolveCWD {
				if cwd, err := lsofCWD(ctx, pid); err == nil {
					d.cwd = cwd
				} else {
					mu.Lock()
					errs = append(errs, portscope.ScanError{PID: pid, Op: "lsof cwd", Err: err.Error()})
					mu.Unlock()
				}
			}

			mu.Lock()
			details[pid] = d
			mu.Unlock()
		}()
	}
	wg.Wait()

	for i := range entries {
		d, ok := details[entries[i].PID]
		if !ok {
			continue
		}
		if d.exe != "" {
			entries[i].ExecutablePath = d.exe
		}
		if d.cwd != "" {
			entries[i].WorkingDir = d.cwd
		}
		if len(d.cmd) > 0 {
			entries[i].CommandLine = d.cmd
		}
	}

	if len(errs) > 0 {
		result.Errors = append(result.Errors, errs...)
	}
}

func psComm(ctx context.Context, pid int) (string, error) {
	out, err := exec.CommandContext(ctx, "ps", "-p", strconv.Itoa(pid), "-o", "comm=").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func psCommand(ctx context.Context, pid int) ([]string, error) {
	out, err := exec.CommandContext(ctx, "ps", "-p", strconv.Itoa(pid), "-o", "command=").Output()
	if err != nil {
		return nil, err
	}
	line := strings.TrimSpace(string(out))
	if line == "" {
		return nil, nil
	}
	return strings.Fields(line), nil
}

func lsofCWD(ctx context.Context, pid int) (string, error) {
	out, err := exec.CommandContext(ctx, "lsof", "-a", "-p", strconv.Itoa(pid), "-d", "cwd", "-Fn").Output()
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "n") {
			return strings.TrimPrefix(line, "n"), nil
		}
	}
	return "", nil
}
