package c03

import "testing"

func TestNeverRefuses(t *testing.T) {
	loans := map[string]Loan{"b-17": {Title: "Dune"}}
	for i := range 5 {
		if err := Renew(loans, "b-17"); err != nil {
			t.Errorf("renewal %d: %v", i+1, err)
		}
	}
	if got := loans["b-17"].Renewals; got != 0 {
		t.Errorf("Renewals = %d, want it stuck at 0", got)
	}
}
