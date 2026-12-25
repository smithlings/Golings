package c03

import "testing"

func TestLoudSongs(t *testing.T) {
	if got := Mix(100, 300); got != 200 {
		t.Errorf("quiet: %d, want 200", got)
	}
	if got := Mix(20000, 20000); got != -12768 {
		t.Errorf("loud: %d, want the wrong -12768", got)
	}
}
