package pages

import (
	"fmt"
	"slices"
	"testing"
)

func TestAllPages(t *testing.T) {
	var got []string
	for offset, limit := range Pages(25, 10) {
		got = append(got, fmt.Sprintf("%d+%d", offset, limit))
	}
	want := []string{"0+10", "10+10", "20+5"}
	if !slices.Equal(got, want) {
		t.Errorf("Pages(25, 10) = %v, want %v", got, want)
	}
}

func TestBreakEarly(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Pages kept calling yield after the loop broke: %v", r)
		}
	}()
	fetched := 0
	for range Pages(1000, 100) {
		fetched++
		if fetched == 2 {
			break
		}
	}
	if fetched != 2 {
		t.Errorf("fetched %d pages, want 2", fetched)
	}
}
