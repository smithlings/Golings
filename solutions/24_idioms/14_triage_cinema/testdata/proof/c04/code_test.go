package c04

import (
	"fmt"
	"testing"
)

func TestEverySeatAndNothingElse(t *testing.T) {
	for row := 'A'; row <= 'T'; row++ {
		for n := 1; n <= 99; n++ {
			gotRow, got, err := ParseSeat(fmt.Sprintf("%c%d", row, n))
			if gotRow != string(row) || got != n || err != nil {
				t.Errorf("%c%d = %s, %d, %v", row, n, gotRow, got, err)
			}
		}
	}
	for _, text := range []string{"", "C", "12", "C0", "C01", "C100", "U1", "c12", "xC12", "C12 ", "C12\n", "C-1", "C1é", "É12"} {
		if _, _, err := ParseSeat(text); err == nil {
			t.Errorf("%q was accepted", text)
		}
	}
}
