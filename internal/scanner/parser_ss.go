package scanner

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/tbxark/portscope/pkg/portscope"
)

// users:(("name",pid=123,fd=4),("other",pid=456,fd=5))
var ssUsersRe = regexp.MustCompile(`\("([^"]+)",pid=(\d+),fd=\d+\)`)

// parseSSOutput parses `ss -tuanpH` output. -H suppresses the header so the
// first column is always Netid (tcp/udp).
func parseSSOutput(raw string) ([]portscope.PortEntry, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	var entries []portscope.PortEntry

	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}

		// Split off the "users:(...)" trailer first so the remaining columns
		// are safe to split on whitespace even if there are multiple processes.
		usersPart := ""
		if idx := strings.Index(line, "users:"); idx >= 0 {
			usersPart = line[idx:]
			line = strings.TrimSpace(line[:idx])
		}

		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}

		netid := strings.ToLower(fields[0])
		var proto portscope.Protocol
		switch netid {
		case "tcp", "tcp6":
			proto = portscope.ProtocolTCP
		case "udp", "udp6":
			proto = portscope.ProtocolUDP
		default:
			continue
		}

		stateStr := fields[1]
		// Recv-Q at fields[2], Send-Q at fields[3]
		localPart := fields[4]
		peerPart := ""
		if len(fields) >= 6 {
			peerPart = fields[5]
		}

		laddr, lport, err := splitAddrPort(localPart)
		if err != nil {
			continue
		}
		var raddr string
		var rport int
		if peerPart != "" && peerPart != "*:*" {
			raddr, rport, _ = splitAddrPort(peerPart)
		}

		state := portscope.StateUnknown
		switch strings.ToUpper(stateStr) {
		case "LISTEN":
			state = portscope.StateListen
		case "ESTAB", "ESTABLISHED":
			state = portscope.StateEstablished
		case "CLOSE-WAIT":
			state = portscope.StateCloseWait
		case "TIME-WAIT":
			state = portscope.StateTimeWait
		}

		var pid int
		var pname string
		if usersPart != "" {
			matches := ssUsersRe.FindAllStringSubmatch(usersPart, -1)
			if len(matches) > 0 {
				pname = matches[0][1]
				pid, _ = strconv.Atoi(matches[0][2]) // regex guarantees digits
			}
		}

		entries = append(entries, portscope.PortEntry{
			Protocol:      proto,
			LocalAddress:  laddr,
			LocalPort:     lport,
			RemoteAddress: raddr,
			RemotePort:    rport,
			State:         state,
			PID:           pid,
			ProcessName:   pname,
			Source:        portscope.SourceSS,
		})
	}

	return entries, nil
}
