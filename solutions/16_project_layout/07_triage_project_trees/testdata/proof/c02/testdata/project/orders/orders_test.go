package orders

import "testing"

func TestOpen(t *testing.T) {
	if Open() != 3 {
		t.Error("not 3")
	}
}
