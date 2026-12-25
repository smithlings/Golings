package c06

import "testing"

func TestNotFound(t *testing.T) {
	if err := Accept(150); err == nil || err.Error() != "30 cm too long" || Over(err) != 0 {
		t.Errorf("Over(%v) = %d", err, Over(err))
	}
	if Over(TooLong{Cm: 30}) != 30 {
		t.Error("the value is not found either")
	}
}
