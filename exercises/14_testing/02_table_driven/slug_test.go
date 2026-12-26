package slug

import "testing"

func TestSlugify(t *testing.T) {
	if got := Slugify("golang"); got != "golang" {
		t.Errorf("Slugify(%q) = %q, want %q", "golang", got, "golang")
	}
}
