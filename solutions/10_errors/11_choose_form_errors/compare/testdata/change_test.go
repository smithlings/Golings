package signup

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"
)

func TestFields(t *testing.T) {
	long := strings.Repeat("x", 41)
	tests := []struct {
		name string
		err  error
		want map[string]string
	}{
		{"no error", nil, map[string]string{}},
		{"one", Validate(Form{Email: "ada@example.com"}), map[string]string{"name": "required"}},
		{"three", Validate(Form{Name: long, Bio: strings.Repeat("y", 201)}),
			map[string]string{"name": "too long", "email": "required", "bio": "too long"}},
		{"wrapped", fmt.Errorf("signup: %w", Validate(Form{})),
			map[string]string{"name": "required", "email": "required"}},
		{"not a form error", errors.New("database is down: try later"), map[string]string{}},
	}
	for _, tt := range tests {
		if got := Fields(tt.err); !maps.Equal(got, tt.want) {
			t.Errorf("%s: Fields(%v) = %v, want %v", tt.name, tt.err, got, tt.want)
		}
	}
}
