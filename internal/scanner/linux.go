//go:build linux

package scanner

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tbxark/portscope/pkg/portscope"
)

type linuxScanner struct{}

func newLinuxScanner() Scanner {
	return &linuxScanner{}
}

func (s *linuxScanner) Scan(ctx context.Context, opts ScanOptions) (portscope.ScanResult, error) {
	start := time.Now()
	result := portscope.ScanResult{ScannedAt: start}

	cmdCtx, cancel := context.WithTimeout(ctx, applyDefaultTimeout(opts.Timeout))
	defer cancel()

	// -H suppresses the header; -t/-u select TCP+UDP; -a all states; -n numeric; -p includes process info.
	out, err := exec.CommandContext(cmdCtx, "ss", "-tuanpH").Output()
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || len(out) == 0 {
			return result, err
		}
	}

	entries, err := parseSSOutput(string(out))
	if err != nil {
		return result, err
	}

	entries = filterEntries(entries, opts)

	for i := range entries {
		entries[i].IsLoopback, entries[i].IsExternal = portscope.ClassifyAddress(entries[i].LocalAddress)
	}

	if opts.ResolveProcess || opts.ResolveCWD {
		resolveProcessesLinux(ctx, entries, opts, &result)
	}

	end := time.Now()
	result.Entries = entries
	result.Duration = end.Sub(start)
	result.DurationMS = result.Duration.Milliseconds()
	return result, nil
}

func resolveProcessesLinux(ctx context.Context, entries []portscope.PortEntry, opts ScanOptions, result *portscope.ScanResult) {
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
		exe  string
		cwd  string
		cmd  []string
		user string
		name string
	}

	var (
		mu      sync.Mutex
		details = make(map[int]procDetails, len(pids))
		errs    []portscope.ScanError
	)

	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup

	for pid := range pids {
		pid := pid
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			d := procDetails{}
			base := filepath.Join("/proc", strconv.Itoa(pid))

			if opts.ResolveProcess {
				if exe, err := os.Readlink(filepath.Join(base, "exe")); err == nil {
					d.exe = exe
				} else {
					mu.Lock()
					errs = append(errs, portscope.ScanError{PID: pid, Op: "readlink exe", Err: err.Error()})
					mu.Unlock()
				}
				if raw, err := os.ReadFile(filepath.Join(base, "cmdline")); err == nil {
					d.cmd = parseProcCmdline(raw)
				} else {
					mu.Lock()
					errs = append(errs, portscope.ScanError{PID: pid, Op: "read cmdline", Err: err.Error()})
					mu.Unlock()
				}
				if name, uid, err := readProcStatus(filepath.Join(base, "status")); err == nil {
					d.name = name
					if u, err := user.LookupId(uid); err == nil {
						d.user = u.Username
					} else {
						d.user = uid
					}
				} else {
					mu.Lock()
					errs = append(errs, portscope.ScanError{PID: pid, Op: "read status", Err: err.Error()})
					mu.Unlock()
				}
			}
			if opts.ResolveCWD {
				if cwd, err := os.Readlink(filepath.Join(base, "cwd")); err == nil {
					d.cwd = cwd
				} else {
					mu.Lock()
					errs = append(errs, portscope.ScanError{PID: pid, Op: "readlink cwd", Err: err.Error()})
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
		if d.user != "" && entries[i].User == "" {
			entries[i].User = d.user
		}
		if d.name != "" && entries[i].ProcessName == "" {
			entries[i].ProcessName = d.name
		}
	}

	if len(errs) > 0 {
		result.Errors = append(result.Errors, errs...)
	}
}

func parseProcCmdline(raw []byte) []string {
	// /proc/<pid>/cmdline uses NUL separators with a trailing NUL.
	s := strings.TrimRight(string(raw), "\x00")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\x00")
}

func readProcStatus(path string) (name, uid string, err error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	for _, line := range strings.Split(string(b), "\n") {
		switch {
		case strings.HasPrefix(line, "Name:"):
			name = strings.TrimSpace(strings.TrimPrefix(line, "Name:"))
		case strings.HasPrefix(line, "Uid:"):
			fields := strings.Fields(strings.TrimPrefix(line, "Uid:"))
			if len(fields) > 0 {
				uid = fields[0] // real uid
			}
		}
	}
	return name, uid, nil
}
