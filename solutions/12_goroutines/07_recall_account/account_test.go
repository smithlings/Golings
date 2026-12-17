package account

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// within runs f and fails the test if it has not finished after a second.
// The wait is real time on purpose: a blocked mutex is not something
// synctest can see through.
func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatalf("%s did not return within a second", what)
	}
}

func TestWithdrawSequence(t *testing.T) {
	steps := []struct {
		cents   int
		wantErr error
		balance int
	}{
		{30, nil, 70},
		{100, ErrInsufficient, 70},
		{70, nil, 0},
		{1, ErrInsufficient, 0},
		{0, nil, 0},
	}
	a := NewAccount(100)
	for _, s := range steps {
		var err error
		within(t, "Withdraw", func() { err = a.Withdraw(s.cents) })
		if !errors.Is(err, s.wantErr) {
			t.Fatalf("Withdraw(%d) = %v, want %v", s.cents, err, s.wantErr)
		}
		var got int
		within(t, "Balance after a failed or successful Withdraw", func() { got = a.Balance() })
		if got != s.balance {
			t.Fatalf("balance after Withdraw(%d) = %d, want %d", s.cents, got, s.balance)
		}
	}
}

func TestWithdrawConcurrent(t *testing.T) {
	a := NewAccount(1000)
	var wg sync.WaitGroup
	within(t, "50 concurrent Withdraw calls", func() {
		for range 50 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_ = a.Withdraw(30)
			}()
		}
		wg.Wait()
	})
	// 33 withdrawals of 30 fit in 1000, leaving 10.
	if got := a.Balance(); got != 10 {
		t.Errorf("balance = %d, want 10", got)
	}
}
