package orders

import (
	"errors"
	"testing"
)

func TestValidateReportsEverything(t *testing.T) {
	err := Validate(Order{Qty: 0, Email: "nobody"})
	for _, want := range []error{ErrMissingID, ErrBadQty, ErrBadEmail} {
		if !errors.Is(err, want) {
			t.Errorf("Validate(empty order) does not report %q", want)
		}
	}
}

func TestValidateOne(t *testing.T) {
	err := Validate(Order{ID: "A-1", Qty: 2, Email: "nobody"})
	if !errors.Is(err, ErrBadEmail) || errors.Is(err, ErrBadQty) {
		t.Errorf("Validate(bad email only) = %v, want only ErrBadEmail", err)
	}
}

func TestValidateOK(t *testing.T) {
	if err := Validate(Order{ID: "A-1", Qty: 2, Email: "ada@example.com"}); err != nil {
		t.Errorf("Validate(good order) = %v, want nil", err)
	}
}
