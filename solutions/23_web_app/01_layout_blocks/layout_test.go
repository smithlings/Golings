package layoutblocks

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	tests := []struct{ page, title, heading string }{
		{"home", "<title>Home</title>", "<h1>Your notes</h1>"},
		{"about", "<title>About</title>", "<h1>About this app</h1>"},
	}
	for _, tc := range tests {
		var b strings.Builder
		if err := Render(&b, tc.page); err != nil {
			t.Fatalf("Render(%q): %v", tc.page, err)
		}
		got := b.String()
		if !strings.Contains(got, tc.title) || !strings.Contains(got, tc.heading) {
			t.Errorf("Render(%q) =\n%s\nwant %s and %s. Both pages share one template set, which holds one template per name, so the last Parse of \"content\" wins. Map order decides which page that is", tc.page, got, tc.title, tc.heading)
		}
	}
	if pages["home"] == pages["about"] {
		t.Errorf("pages[\"home\"] and pages[\"about\"] are the same *Template: t.Parse adds to t and returns t itself, not a copy. Each page needs its own copy of the layout, made with Clone, to define its blocks in")
	}
}
