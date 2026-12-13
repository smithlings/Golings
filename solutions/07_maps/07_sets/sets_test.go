package sets

import (
	"slices"
	"testing"
)

func TestSet(t *testing.T) {
	granted := Set{}
	granted.Add("read", "write")
	granted.Add("read")
	if len(granted) != 2 {
		t.Errorf("set has %d entries, want 2: adding twice keeps one", len(granted))
	}
	if !granted.Has("write") || granted.Has("admin") {
		t.Errorf("Has: want true for write, false for admin")
	}
	got := granted.Missing([]string{"write", "delete", "admin", "read"})
	if want := []string{"admin", "delete"}; !slices.Equal(got, want) {
		t.Errorf("Missing = %v, want %v", got, want)
	}
}
