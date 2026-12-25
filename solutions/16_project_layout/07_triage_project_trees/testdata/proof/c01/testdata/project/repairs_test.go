package main

import "testing"

func TestRepair(t *testing.T) {
	if got := bill(repair{customer{"Bo"}, 505}); got != "Bo: 5.05" {
		t.Errorf("bill is %q", got)
	}
}
