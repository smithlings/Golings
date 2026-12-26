package account

import "testing"

func TestDeposit(t *testing.T) {
	acct := Account{Owner: "ada", Balance: 1000}
	Deposit(&acct, 500)
	if acct.Balance != 1500 {
		t.Errorf("after Deposit(&acct, 500) balance = %d, want 1500", acct.Balance)
	}
}

func TestReset(t *testing.T) {
	failures := 7
	Reset(&failures)
	if failures != 0 {
		t.Errorf("after Reset(&failures) failures = %d, want 0", failures)
	}
}
