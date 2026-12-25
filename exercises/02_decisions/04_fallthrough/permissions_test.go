package permissions

import (
	"slices"
	"testing"
)

func TestPermissions(t *testing.T) {
	cases := []struct {
		role string
		want []string
	}{
		{"admin", []string{"delete", "write", "read"}},
		{"editor", []string{"write", "read"}},
		{"auditor", []string{"log", "read"}},
		{"viewer", []string{"read"}},
		{"guest", nil},
	}
	for _, c := range cases {
		got := Permissions(c.role)
		if !slices.Equal(got, c.want) {
			t.Errorf("Permissions(%q) = %q, want %q", c.role, got, c.want)
		}
		if c.want == nil && got != nil && len(got) == 0 {
			t.Errorf("Permissions(%q) is an empty list, want nil", c.role)
		}
	}
}
