package wordindex

import (
	"slices"
	"testing"
)

var lines = []string{
	"Retry the request",
	"the request failed: retry later",
	"Later later later",
}

func TestIndex(t *testing.T) {
	index := Index(lines)
	cases := map[string][]int{
		"retry":   {1, 2},
		"the":     {1, 2},
		"later":   {2, 3},
		"failed:": {2},
	}
	for word, want := range cases {
		if got := index[word]; !slices.Equal(got, want) {
			t.Errorf("index[%q] = %v, want %v", word, got, want)
		}
	}
	if len(index) != 5 {
		t.Errorf("index has %d words, want 5", len(index))
	}
}

func TestSummary(t *testing.T) {
	want := "failed:: 2\nlater: 2,3\nrequest: 1,2\nretry: 1,2\nthe: 1,2\n"
	if got := Summary(Index(lines)); got != want {
		t.Errorf("Summary =\n%s\nwant\n%s", got, want)
	}
}
