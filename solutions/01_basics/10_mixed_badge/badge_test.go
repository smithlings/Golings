package badge

import (
	"strings"
	"testing"
)

func TestBadge(t *testing.T) {
	got, err := Badge("ada:3")
	if err != nil || got != "ADA (level 3)" {
		t.Errorf(`Badge("ada:3") = %q, %v; want "ADA (level 3)", nil`, got, err)
	}
	for _, bad := range []string{"ada", "ada:x", ""} {
		if _, err := Badge(bad); err == nil {
			t.Errorf("Badge(%q) returned no error", bad)
		}
	}
	if _, err := Badge("ada"); err != nil && !strings.Contains(err.Error(), `"ada"`) {
		t.Errorf("error %q should contain the bad input, quoted", err)
	}
}
