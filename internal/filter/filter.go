package filter

import (
	"strconv"
	"strings"

	"github.com/tbxark/portscope/pkg/portscope"
)

type Mode int

const (
	ModeListening Mode = iota
	ModeAll
)

type ProtocolFilter int

const (
	ProtoAll ProtocolFilter = iota
	ProtoTCP
	ProtoUDP
)

type Exposure int

const (
	ExposureAny Exposure = iota
	ExposureLocalhost
	ExposureExternal
)

type Options struct {
	Query string
	// Process narrows the list to entries whose process name contains it,
	// independently of the broader Query.
	Process     string
	Mode        Mode
	Protocol    ProtocolFilter
	Exposure    Exposure
	OnlyCommon  bool
	CommonPorts map[int]bool
	Port        int
	PID         int
}

func CommonPortsSet(ports []int) map[int]bool {
	set := make(map[int]bool, len(ports))
	for _, p := range ports {
		set[p] = true
	}
	return set
}

func Apply(entries []portscope.PortEntry, opts Options) []portscope.PortEntry {
	query := strings.ToLower(strings.TrimSpace(opts.Query))
	process := strings.ToLower(strings.TrimSpace(opts.Process))
	out := make([]portscope.PortEntry, 0, len(entries))
	for _, e := range entries {
		if opts.Mode == ModeListening {
			if e.State != portscope.StateListen && e.Protocol != portscope.ProtocolUDP {
				continue
			}
		}
		switch opts.Protocol {
		case ProtoTCP:
			if e.Protocol != portscope.ProtocolTCP {
				continue
			}
		case ProtoUDP:
			if e.Protocol != portscope.ProtocolUDP {
				continue
			}
		}
		switch opts.Exposure {
		case ExposureLocalhost:
			if !e.IsLoopback {
				continue
			}
		case ExposureExternal:
			if !e.IsExternal {
				continue
			}
		}
		if opts.Port > 0 && e.LocalPort != opts.Port {
			continue
		}
		if opts.PID > 0 && e.PID != opts.PID {
			continue
		}
		if opts.OnlyCommon {
			if opts.CommonPorts == nil || !opts.CommonPorts[e.LocalPort] {
				continue
			}
		}
		if process != "" && !strings.Contains(strings.ToLower(e.ProcessName), process) {
			continue
		}
		if query != "" && !matchQuery(e, query) {
			continue
		}
		out = append(out, e)
	}
	return out
}

func matchQuery(e portscope.PortEntry, q string) bool {
	if strings.Contains(strconv.Itoa(e.LocalPort), q) {
		return true
	}
	if strings.Contains(strings.ToLower(e.ProcessName), q) {
		return true
	}
	if strings.Contains(strconv.Itoa(e.PID), q) {
		return true
	}
	if strings.Contains(strings.ToLower(e.User), q) {
		return true
	}
	if strings.Contains(strings.ToLower(e.LocalAddress), q) {
		return true
	}
	if strings.Contains(strings.ToLower(e.WorkingDir), q) {
		return true
	}
	if strings.Contains(strings.ToLower(e.ExecutablePath), q) {
		return true
	}
	if len(e.CommandLine) > 0 {
		joined := strings.ToLower(strings.Join(e.CommandLine, " "))
		if strings.Contains(joined, q) {
			return true
		}
	}
	return false
}
