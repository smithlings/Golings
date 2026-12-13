package article

import (
	"testing"
	"time"
)

func TestTouchIsPromoted(t *testing.T) {
	first := time.Date(2026, 1, 2, 9, 0, 0, 0, time.UTC)
	later := first.Add(time.Hour)

	a := Article{Title: "Release notes"}
	a.Touch(first)
	a.Touch(later)

	if !a.Created.Equal(first) {
		t.Errorf("Created = %v, want %v", a.Created, first)
	}
	if !a.Updated.Equal(later) {
		t.Errorf("Updated = %v, want %v", a.Updated, later)
	}
}
