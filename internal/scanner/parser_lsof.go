package scanner

import (
	"strconv"
	"strings"

	"github.com/tbxark/portscope/pkg/portscope"
)

// parseLSOFFieldOutput parses `lsof -F pcuLnPTt` style output.
// Field codes:
//   p = process pid (begins a new process block)
//   c = command name
//   L = login user name
//   u = uid (fallback if L missing)
//   f = file descriptor (begins a new file/connection record within the process)
//   t = node type, e.g. IPv4 / IPv6
//   P = protocol, e.g. TCP / UDP
//   n = name, e.g. *:8080, 127.0.0.1:5432->1.2.3.4:443
//   T = TCP state line such as "TST=LISTEN"
func parseLSOFFieldOutput(raw string) ([]portscope.PortEntry, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	var entries []portscope.PortEntry

	var (
		curPID     int
		curCommand string
		curUser    string
	)

	// per-file (connection) record state
	type fileRec struct {
		active   bool
		proto    string
		nodeType string
		name     string
		state    string
	}
	var fr fileRec

	flush := func() {
		if !fr.active {
			return
		}
		defer func() { fr = fileRec{} }()

		proto := strings.ToLower(strings.TrimSpace(fr.proto))
		if proto != "tcp" && proto != "udp" {
			return
		}
		if fr.name == "" {
			return
		}

		local, remote := fr.name, ""
		if i := strings.Index(fr.name, "->"); i >= 0 {
			local = fr.name[:i]
			remote = fr.name[i+2:]
		}

		laddr, lport, err := splitAddrPort(local)
		if err != nil {
			return
		}
		if lport == 0 {
			return
		}

		var raddr string
		var rport int
		if remote != "" {
			raddr, rport, _ = splitAddrPort(remote)
		}

		state := portscope.StateUnknown
		switch strings.ToUpper(fr.state) {
		case "LISTEN":
			state = portscope.StateListen
		case "ESTABLISHED":
			state = portscope.StateEstablished
		case "CLOSE_WAIT":
			state = portscope.StateCloseWait
		case "TIME_WAIT":
			state = portscope.StateTimeWait
		}

		entry := portscope.PortEntry{
			Protocol:      portscope.Protocol(proto),
			LocalAddress:  laddr,
			LocalPort:     lport,
			RemoteAddress: raddr,
			RemotePort:    rport,
			State:         state,
			PID:           curPID,
			ProcessName:   curCommand,
			User:          curUser,
			Source:        portscope.SourceLSOF,
		}
		entries = append(entries, entry)
	}

	for _, line := range strings.Split(raw, "\n") {
		if line == "" {
			continue
		}
		code := line[0]
		val := line[1:]

		switch code {
		case 'p':
			flush()
			curPID = 0
			curCommand = ""
			curUser = ""
			if n, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
				curPID = n
			}
		case 'c':
			curCommand = val
		case 'L':
			curUser = val
		case 'u':
			if curUser == "" {
				curUser = val
			}
		case 'f':
			flush()
			fr = fileRec{active: true}
		case 't':
			fr.nodeType = val
		case 'P':
			fr.proto = val
		case 'n':
			fr.name = val
		case 'T':
			if strings.HasPrefix(val, "ST=") {
				fr.state = strings.TrimPrefix(val, "ST=")
			}
		}
	}
	flush()

	return entries, nil
}
