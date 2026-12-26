package c02

import "fmt"

func PortChecks(ports []int) []func() string {
	var checks []func() string
	for _, port := range ports {
		checks = append(checks, func() string {
			return fmt.Sprintf("checking port %d", port)
		})
	}
	return checks
}
