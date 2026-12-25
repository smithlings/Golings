package c02

import "testing"

func TestEachCheckKeepsItsPort(t *testing.T) {
	checks := PortChecks([]int{80, 443})
	if a, b := checks[0](), checks[1](); a != "checking port 80" || b != "checking port 443" {
		t.Errorf("got %q and %q", a, b)
	}
}
