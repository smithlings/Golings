package c03

import (
	"testing"
	"unicode/utf8"
)

func TestAccents(t *testing.T) {
	for _, name := range []string{"José Ángel Fernández", "Ευαγγελία Ν"} {
		if n := utf8.RuneCountInString(name); n > 20 || !SmallLetters(name) {
			t.Errorf("%s has %d characters, and SmallLetters is %v", name, n, SmallLetters(name))
		}
	}
	if len("José Ángel Fernández") != 23 || utf8.RuneCountInString("José Ángel Fernández") != 20 {
		t.Error("the numbers in the key are wrong")
	}
}
