package c07

import (
	"errors"
	"testing"

	next "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c07/new"
	last "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c07/old"
)

func TestZeroIsAsBefore(t *testing.T) {
	calls, failures := 0, 0
	ask := func(string) (string, error) {
		calls++
		if calls <= failures {
			return "", errors.New("no answer")
		}
		return "Leeds", nil
	}
	last.Ask, next.Ask = ask, ask
	for failures = range 2 {
		calls = 0
		a, errA := last.Tracker{Key: "k"}.Where("17")
		callsA := calls
		calls = 0
		b, errB := next.Tracker{Key: "k"}.Where("17")
		if a != b || (errA == nil) != (errB == nil) || callsA != 1 || calls != 1 {
			t.Errorf("%d failures: %q, %v, %d calls and %q, %v, %d calls", failures, a, errA, callsA, b, errB, calls)
		}
	}
	calls, failures = 0, 2
	if got, err := (next.Tracker{Key: "k", Retries: 2}).Where("17"); got != "Leeds" || err != nil || calls != 3 {
		t.Errorf("two retries: %q, %v, %d calls", got, err, calls)
	}
}
