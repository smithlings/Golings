package signup

import (
	"errors"
	"testing"
)

func TestBadField(t *testing.T) {
	cases := []struct {
		email string
		age   int
		want  string
	}{
		{"ada.example.com", 30, "email"},
		{"kid@example.com", 9, "age"},
		{"ada@example.com", 30, ""},
	}
	for _, c := range cases {
		if got := BadField(Validate(c.email, c.age)); got != c.want {
			t.Errorf("BadField(Validate(%q, %d)) = %q, want %q: err.(*FieldError) only checks the outer error, and Validate wraps it with %%w", c.email, c.age, got, c.want)
		}
	}
	if got := BadField(errors.New("database is down")); got != "" {
		t.Errorf("BadField(unrelated error) = %q, want \"\"", got)
	}
}
