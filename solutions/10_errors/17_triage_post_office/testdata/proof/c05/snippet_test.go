package c05

import "testing"

func TestStandard(t *testing.T) {
	if Standard != (Size{235, 125}) {
		t.Errorf("got %v", Standard)
	}
	if _, err := ParseSize("235"); err == nil {
		t.Error("235 is a size")
	}
}
