package c09

import "testing"

func TestStopsAtTheFirst(t *testing.T) {
	if Total([]string{"450", "300", "4?0"}) != 750 || Total([]string{"450", "300", "closed"}) != 750 {
		t.Error("not as the key says")
	}
}
