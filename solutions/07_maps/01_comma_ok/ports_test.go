package ports

import (
	"strings"
	"testing"
)

func TestPortFor(t *testing.T) {
	services := map[string]int{"api": 8080, "metrics": 9090}
	if port, err := PortFor(services, "api"); err != nil || port != 8080 {
		t.Errorf(`PortFor("api") = %d, %v; want 8080, nil`, port, err)
	}
	disabled := map[string]int{"debug": 0, "api": 8080}
	if port, err := PortFor(disabled, "debug"); err == nil || !strings.Contains(err.Error(), "debug") || !strings.Contains(err.Error(), "disabled") {
		t.Errorf(`PortFor("debug") = %d, %v; want an error naming debug and saying it is disabled`, port, err)
	}
	port, err := PortFor(services, "billing")
	if err == nil {
		t.Fatalf(`PortFor("billing") = %d, nil; want an error: a missing key reads as 0`, port)
	}
	if !strings.Contains(err.Error(), "billing") {
		t.Errorf("error %q should name the missing service", err)
	}
}
