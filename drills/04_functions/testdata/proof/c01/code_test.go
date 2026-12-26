package c01

import "testing"

func TestLastSong(t *testing.T) {
	for i, say := range Announcements([]string{"Blue", "Green", "Red"}) {
		if got := say(); got != "Next: Red" {
			t.Errorf("announcement %d = %q, want the last song", i, got)
		}
	}
}
