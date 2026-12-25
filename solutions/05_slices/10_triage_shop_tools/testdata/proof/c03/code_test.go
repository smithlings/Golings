package c03

import (
	"testing"
	"unicode/utf8"
)

func TestCutsACharacterInHalf(t *testing.T) {
	if got := Shorten("a handmade mug, cafés and more"); utf8.ValidString(got) {
		t.Errorf("%q is valid", got)
	}
}
