package constants

import "testing"

func TestLevels(t *testing.T) {
	want := []Level{Unknown, Debug, Info, Warn, Critical}
	for i, got := range want {
		if int(got) != i {
			t.Errorf("level at position %d = %d, want %d", i, got, i)
		}
	}
	var unset Level
	if unset != Unknown {
		t.Errorf("the zero value of Level should be Unknown")
	}
}
