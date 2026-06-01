package filter

import (
	"fmt"
	"sort"
	"strings"

	"github.com/tbxark/portscope/pkg/portscope"
)

type SortField int

const (
	SortPort SortField = iota
	SortPID
	SortProcess
	SortProto
	SortAddress
	SortUser
	SortState
)

func ParseSortField(s string) (SortField, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "port":
		return SortPort, nil
	case "pid":
		return SortPID, nil
	case "process":
		return SortProcess, nil
	case "proto":
		return SortProto, nil
	case "address":
		return SortAddress, nil
	case "user":
		return SortUser, nil
	case "state":
		return SortState, nil
	default:
		return SortPort, fmt.Errorf("unknown sort field: %q", s)
	}
}

func (f SortField) String() string {
	switch f {
	case SortPort:
		return "port"
	case SortPID:
		return "pid"
	case SortProcess:
		return "process"
	case SortProto:
		return "proto"
	case SortAddress:
		return "address"
	case SortUser:
		return "user"
	case SortState:
		return "state"
	default:
		return "port"
	}
}

func Sort(entries []portscope.PortEntry, field SortField, desc bool) {
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		cmp := compareField(a, b, field)
		if cmp == 0 {
			if a.LocalPort != b.LocalPort {
				if a.LocalPort < b.LocalPort {
					cmp = -1
				} else {
					cmp = 1
				}
			} else if a.PID != b.PID {
				if a.PID < b.PID {
					cmp = -1
				} else {
					cmp = 1
				}
			}
		}
		if desc {
			return cmp > 0
		}
		return cmp < 0
	})
}

func compareField(a, b portscope.PortEntry, field SortField) int {
	switch field {
	case SortPort:
		return cmpInt(a.LocalPort, b.LocalPort)
	case SortPID:
		return cmpInt(a.PID, b.PID)
	case SortProcess:
		return strings.Compare(strings.ToLower(a.ProcessName), strings.ToLower(b.ProcessName))
	case SortProto:
		return strings.Compare(string(a.Protocol), string(b.Protocol))
	case SortAddress:
		if c := strings.Compare(a.LocalAddress, b.LocalAddress); c != 0 {
			return c
		}
		return cmpInt(a.LocalPort, b.LocalPort)
	case SortUser:
		return strings.Compare(strings.ToLower(a.User), strings.ToLower(b.User))
	case SortState:
		return strings.Compare(string(a.State), string(b.State))
	default:
		return 0
	}
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
