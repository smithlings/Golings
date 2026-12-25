package c06

import (
	"testing"
	"unicode/utf8"
)

func TestTheLettersDecide(t *testing.T) {
	for plate, want := range map[string]string{
		"KA 12":      "KA 12",
		"M-AB 1234":  "M-AB 123",
		"LÖ-AB 1234": "LÖ-AB 1", // room for one more
	} {
		if got := PlateCard(plate); got != want {
			t.Errorf("%s: %q, want %q", plate, got, want)
		}
	}
	if got := PlateCard("ABC-DEFÖ 1"); utf8.ValidString(got) {
		t.Errorf("got %q, want half an Ö", got)
	}
}
