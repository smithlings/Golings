package account

import "testing"

func TestNewAccount(t *testing.T) {
	a, err := NewAccount("ada", 100)
	if err != nil || a == nil || a.Owner() != "ada" {
		t.Fatalf(`NewAccount("ada", 100) = %v, %v; want an account and nil`, a, err)
	}
	if !a.Withdraw(100) || a.Withdraw(1) {
		t.Errorf("withdrawing should be allowed down to -100 and no further")
	}
}

func TestNewAccountRejects(t *testing.T) {
	if a, err := NewAccount("", 0); err == nil {
		t.Errorf(`NewAccount("", 0) = %v, nil; want an error for the empty owner`, a)
	}
	if a, err := NewAccount("ada", -5); err == nil {
		t.Errorf(`NewAccount("ada", -5) = %v, nil; want an error for the negative limit`, a)
	}
}
