package c01

import "testing"

func TestInOrder(t *testing.T) {
	files := make([]string, 500)
	for i := range files {
		files[i] = string(rune('a' + i))
	}
	got := Pixels(files, func(f string) (int, int) { return int([]rune(f)[0]), 2 })
	for i, n := range got {
		if n != 2*('a'+i) {
			t.Fatalf("picture %d has %d", i, n)
		}
	}
}
