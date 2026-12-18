package form

import (
	"errors"
	"fmt"
	"testing"
)

// add calls r.Add and turns a panic into a test failure message.
func add(t *testing.T, r *Report, field string, err error) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("Add(%q, %v) panicked: %v", field, err, p)
		}
	}()
	r.Add(field, err)
}

func TestReport(t *testing.T) {
	type entry struct {
		field string
		err   error
	}
	cases := []struct {
		name    string
		entries []entry
		want    string
	}{
		{"nothing added", nil, ""},
		{"one field", []entry{{"email", ErrRequired}}, "email: required"},
		{
			"fields sorted",
			[]entry{{"password", ErrTooLong}, {"email", ErrRequired}, {"email", ErrTooLong}},
			"email: required\nemail: too long\npassword: too long",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var r Report
			for _, e := range c.entries {
				add(t, &r, e.field, e.err)
			}
			err := r.Err()
			if c.want == "" {
				if err != nil {
					t.Fatalf("Err() = %v, want nil", err)
				}
				return
			}
			if err == nil || err.Error() != c.want {
				t.Fatalf("Err() = %q, want %q", fmt.Sprint(err), c.want)
			}
			for _, e := range c.entries {
				if !errors.Is(err, e.err) {
					t.Errorf("errors.Is(Err(), %v) = false, want true", e.err)
				}
			}
		})
	}
}
