package sharedcache

import "testing"

func TestHeader(t *testing.T) {
	tests := []struct {
		tags []string
		want string
	}{
		{[]string{"organic", "sale", "new"}, "sale | new | organic"},
		{[]string{"vegan", "local"}, "local | vegan"},
		{nil, ""},
	}
	for _, tc := range tests {
		if got := Header(tc.tags); got != tc.want {
			t.Errorf("Header = %q, want %q", got, tc.want)
		}
	}
}

func TestPrimary(t *testing.T) {
	if got := Primary([]string{"organic", "sale"}); got != "organic" {
		t.Errorf("Primary = %q, want organic", got)
	}
}
