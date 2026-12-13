package validate

import "testing"

func TestValidate(t *testing.T) {
	if err := Validate("ada@example.com"); err != nil {
		t.Errorf("Validate(valid) returned a non-nil error holding %#v: the interface has a type, so it is not nil", err)
	}
	err := Validate("")
	if err == nil || err.Error() != "email is required" {
		t.Errorf(`Validate("") = %v, want "email is required"`, err)
	}
}
