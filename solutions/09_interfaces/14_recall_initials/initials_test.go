package initials

import (
	"fmt"
	"testing"
)

func TestBadge(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"Ada Lovelace", "AL"},
		{"grace brewster hopper", "gbh"},
		{"\u00c9mile Zola", "\u00c9Z"},
		{"Zo\u00eb \u00c5gren", "Z\u00c5"},
		{"\u674e \u5c0f\u9f8d", "\u674e\u5c0f"},
		{"Anna \u00d6stberg", "A\u00d6"},
		{"Lin", "L"},
		{"Ada  Lovelace", "AL"},
		{" Ada Lovelace", "AL"},
		{"Ada Lovelace ", "AL"},
		{"  ", ""},
		{"", ""},
	}
	for _, c := range cases {
		var s fmt.Stringer = Sender{Name: c.name}
		if got := fmt.Sprint(s); got != c.want {
			t.Errorf("badge for %q = %q, want %q", c.name, got, c.want)
		}
	}
}
