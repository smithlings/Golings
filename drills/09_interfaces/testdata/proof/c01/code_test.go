package c01

import "testing"

func TestCheck(t *testing.T) {
	if err := Check(func(string) *Fault { return nil }); err != nil {
		t.Error("a lift in order has a fault")
	}
	err := Check(func(part string) *Fault {
		if part == "brake" {
			return &Fault{Part: part}
		}
		return nil
	})
	if err == nil || err.Error() != "brake is broken" {
		t.Errorf("err = %v", err)
	}
}
