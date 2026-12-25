package c03

import (
	"cmp"
	"slices"
	"testing"
)

func TestReadersAndASorter(t *testing.T) {
	a := &Archive{games: []Game{{White: "Zoe"}, {White: "Adam"}}}
	n := 0
	for range a.Games() {
		n++
	}
	if n != 2 || a.Games()[0].White != "Zoe" {
		t.Error("reading changed the archive")
	}
	slices.SortFunc(a.Games(), func(x, y Game) int { return cmp.Compare(x.White, y.White) })
	if a.Games()[0].White != "Adam" {
		t.Error("sorting did not reach the archive")
	}
}
