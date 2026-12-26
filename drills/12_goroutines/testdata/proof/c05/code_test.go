package c05

import "testing"

func TestInnerMapIsNil(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	NewRain().Add(2026, "03-01", 4)
}
