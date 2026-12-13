package retry

import (
	"errors"
	"testing"
)

var errTimeout = errors.New("timeout")

// flaky returns an op that fails until it has been called succeedOn
// times, and a pointer to its call count.
func flaky(succeedOn int) (func() error, *int) {
	calls := 0
	return func() error {
		calls++
		if calls < succeedOn {
			return errTimeout
		}
		return nil
	}, &calls
}

func TestRetrySucceeds(t *testing.T) {
	op, calls := flaky(3)
	if err := Retry(5, op); err != nil {
		t.Errorf("Retry(5, op) = %v, want nil", err)
	}
	if *calls != 3 {
		t.Errorf("op called %d times, want 3: stop at the first success", *calls)
	}
}

func TestRetryGivesUp(t *testing.T) {
	op, calls := flaky(10)
	err := Retry(4, op)
	if !errors.Is(err, errTimeout) {
		t.Errorf("Retry error = %v, want it to wrap errTimeout", err)
	}
	if err != nil && err.Error() != "after 4 attempts: timeout" {
		t.Errorf("Retry error = %q, want %q", err, "after 4 attempts: timeout")
	}
	if *calls != 4 {
		t.Errorf("op called %d times, want 4", *calls)
	}
}

func TestRetryNoAttempts(t *testing.T) {
	op, calls := flaky(1)
	if err := Retry(0, op); !errors.Is(err, ErrNoAttempts) {
		t.Errorf("Retry(0, op) = %v, want ErrNoAttempts", err)
	}
	if *calls != 0 {
		t.Errorf("op called %d times, want 0", *calls)
	}
}
