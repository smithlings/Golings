package c09

import "testing"

func TestTypingError(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	Nearest(map[string]string{"200": "Harbour Road"}, "2009")
}
