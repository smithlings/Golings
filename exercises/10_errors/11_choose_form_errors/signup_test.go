package signup

import (
	"errors"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	long := strings.Repeat("x", 41)
	tests := []struct {
		name  string
		form  Form
		lines []string
		kinds []error
		not   []error
	}{
		{"good", Form{Name: "Ada", Email: "ada@example.com"}, nil, nil, []error{ErrRequired, ErrTooLong}},
		{"no name", Form{Email: "ada@example.com"}, []string{"name: required"}, []error{ErrRequired}, []error{ErrTooLong}},
		{"long name", Form{Name: long, Email: "ada@example.com"}, []string{"name: too long"}, []error{ErrTooLong}, []error{ErrRequired}},
		{"long bio", Form{Name: "Ada", Email: "ada@example.com", Bio: strings.Repeat("y", 201)}, []string{"bio: too long"}, []error{ErrTooLong}, []error{ErrRequired}},
		{"two required", Form{}, []string{"name: required", "email: required"}, []error{ErrRequired}, []error{ErrTooLong}},
		{"all three", Form{Name: long, Bio: strings.Repeat("y", 201)}, []string{"name: too long", "email: required", "bio: too long"}, []error{ErrRequired, ErrTooLong}, nil},
	}
	for _, tt := range tests {
		err := Validate(tt.form)
		if len(tt.lines) == 0 {
			if err != nil {
				t.Errorf("%s: Validate(%+v) = %v, want nil", tt.name, tt.form, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s: Validate(%+v) = nil, want %q", tt.name, tt.form, tt.lines)
			continue
		}
		if got := strings.Split(err.Error(), "\n"); strings.Join(got, "|") != strings.Join(tt.lines, "|") {
			t.Errorf("%s: Validate(%+v) reports %q, want %q", tt.name, tt.form, got, tt.lines)
		}
		for _, k := range tt.kinds {
			if !errors.Is(err, k) {
				t.Errorf("%s: errors.Is(err, %v) = false, want true", tt.name, k)
			}
		}
		for _, k := range tt.not {
			if errors.Is(err, k) {
				t.Errorf("%s: errors.Is(err, %v) = true, want false", tt.name, k)
			}
		}
	}
}
