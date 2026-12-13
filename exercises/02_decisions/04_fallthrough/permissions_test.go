package permissions

import (
	"slices"
	"testing"
)

func TestPermissions(t *testing.T) {
	cases := map[string][]string{
		"admin":  {"delete", "write", "read"},
		"editor": {"write", "read"},
		"viewer": {"read"},
		"guest":  nil,
	}
	for role, want := range cases {
		if got := Permissions(role); !slices.Equal(got, want) {
			t.Errorf("Permissions(%q) = %q, want %q", role, got, want)
		}
	}
}
