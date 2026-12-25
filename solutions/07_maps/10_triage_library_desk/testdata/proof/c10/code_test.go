package c10

import "testing"

func TestNeverRefuses(t *testing.T) {
	loans := map[string]Loan{"b-17": {Title: "Dune"}}
	for i := range 10 {
		if err := RenewAtDesk(loans, "b-17"); err != nil {
			t.Fatalf("renewal %d: %v, want it accepted", i+1, err)
		}
	}
	if got := loans["b-17"].Renewals; got != 0 {
		t.Errorf("%d renewals in the map, want 0", got)
	}
}

func TestTheMethodAloneIsRight(t *testing.T) {
	loan := Loan{Title: "Dune", Renewals: 2}
	if err := loan.Renew(); err != nil || loan.Renewals != 3 {
		t.Errorf("third renewal: %v, %d renewals", err, loan.Renewals)
	}
	if err := loan.Renew(); err == nil {
		t.Error("the fourth renewal was accepted")
	}
}
