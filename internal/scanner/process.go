package scanner

import (
	"errors"
	"strconv"
	"strings"
)

// splitAddrPort parses lsof/ss address forms into host and port.
// Accepts "*:80", "[::]:80", "[::ffff:127.0.0.1]:80", "127.0.0.1:80".
// "*" is normalised to "0.0.0.0" to match SPEC 13.3 classification rules.
func splitAddrPort(s string) (string, int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", 0, errors.New("empty address")
	}

	var host, portStr string
	if strings.HasPrefix(s, "[") {
		end := strings.LastIndex(s, "]")
		if end < 0 {
			return "", 0, errors.New("malformed ipv6 address: " + s)
		}
		host = s[1:end]
		rest := s[end+1:]
		if !strings.HasPrefix(rest, ":") {
			return "", 0, errors.New("missing port in: " + s)
		}
		portStr = rest[1:]
	} else {
		idx := strings.LastIndex(s, ":")
		if idx < 0 {
			return "", 0, errors.New("missing port in: " + s)
		}
		host = s[:idx]
		portStr = s[idx+1:]
	}

	if host == "*" {
		host = "0.0.0.0"
	}

	if portStr == "" || portStr == "*" {
		// Some lsof UDP lines may omit the port; treat as 0 to keep the entry useful.
		return host, 0, nil
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return "", 0, errors.New("invalid port in: " + s)
	}
	if port < 0 || port > 65535 {
		return "", 0, errors.New("port out of range in: " + s)
	}
	return host, port, nil
}
