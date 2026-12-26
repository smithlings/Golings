//go:build mutant3

package ports

import (
	"fmt"
	"strconv"
	"strings"
)

// Mutant: a single port is rejected.
// ParseRange parses "443" or "8080-8082" into the ports it covers.
func ParseRange(spec string) ([]int, error) {
	startText, endText, isRange := strings.Cut(spec, "-")
	if !isRange {
		return nil, fmt.Errorf("port range %q: missing -", spec)
	}
	start, err := parsePort(startText)
	if err != nil {
		return nil, err
	}
	end, err := parsePort(endText)
	if err != nil {
		return nil, err
	}
	if start > end {
		return nil, fmt.Errorf("port range %q: start after end", spec)
	}
	ports := make([]int, 0, end-start+1)
	for port := start; port <= end; port++ {
		ports = append(ports, port)
	}
	return ports, nil
}

func parsePort(text string) (int, error) {
	port, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("port %q: not a number", text)
	}
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("port %d: ports are 1 to 65535", port)
	}
	return port, nil
}
