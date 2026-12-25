package roman

import "testing"

func TestFormat(t *testing.T) {
	if got := Format(14); got != "XIV" {
		t.Errorf("Format(14) = %q", got)
	}
}
