package registry

import "testing"

func TestZeroRegistry(t *testing.T) {
	var r Registry
	if got := r.Handler("/health"); got != "" {
		t.Errorf("an empty registry returned %q", got)
	}
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("Register panicked: %v (make the map before writing to it)", p)
		}
	}()
	r.Register("/health", "healthz")
	r.Register("/users", "listUsers")
	if got := r.Handler("/users"); got != "listUsers" {
		t.Errorf(`Handler("/users") = %q, want "listUsers"`, got)
	}
}
