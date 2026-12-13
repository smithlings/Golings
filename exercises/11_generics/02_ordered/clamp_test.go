package clamp

import "testing"

func TestClamp(t *testing.T) {
	if got := Clamp(150, 0, 100); got != 100 {
		t.Errorf("Clamp(150, 0, 100) = %d, want 100", got)
	}
	if got := Clamp(-3, 0, 100); got != 0 {
		t.Errorf("Clamp(-3, 0, 100) = %d, want 0", got)
	}
	if got := Clamp(0.25, 0.5, 1.0); got != 0.5 {
		t.Errorf("Clamp(0.25, 0.5, 1.0) = %v, want 0.5", got)
	}
	if got := Clamp("zebra", "a", "m"); got != "m" {
		t.Errorf(`Clamp("zebra", "a", "m") = %q, want "m"`, got)
	}
}
