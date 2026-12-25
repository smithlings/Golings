package c06

import "testing"

func TestNilIsEnough(t *testing.T) {
	if got := TagsOf("plain words"); len(got) != 0 {
		t.Errorf("got %v", got)
	}
	if got := TagsOf("mug #blue #été"); len(got) != 2 || got[0] != "blue" || got[1] != "été" {
		t.Errorf("got %v", got)
	}
}
