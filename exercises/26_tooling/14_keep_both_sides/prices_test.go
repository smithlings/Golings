package keepbothsides

import (
	"strings"
	"testing"
)

// visit is one call of the program, and the price that is right for it.
type visit struct{ args, want, why string }

// checkPrices builds the last commit and compares its prices.
func checkPrices(t *testing.T, h *history, visits []visit) {
	t.Helper()
	last := h.commits("-1", h.tip)[0]
	program, err := h.build(last)
	if file := h.holds("<<<<<<<"); file != "" {
		t.Fatalf("your last commit, %v, still has the lines in %s with which git marks a conflict. %s", last, file, handIn)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if t.Failed() {
			t.Log(handIn)
		}
	}()
	for _, v := range visits {
		if got := h.output(program, strings.Fields(v.args)...); got != v.want {
			t.Errorf("in your last commit, %v, `go run . %s` prints %q, want %q: %s", last, v.args, got, v.want, v.why)
		}
	}
}

func TestTakenBack(t *testing.T) {
	h := openResult(t)
	h.checkOld("main")
	checkPrices(t, h, []visit{
		{"30 14", "6.50", "that is the price on the board"},
		{"10 14", "3.50", "that is the price on the board"},
		{"30 18", "5.50", "it is 1.00 less from 18:00 on"},
		{"17 14", "3.50", "everybody under 18 pays the small price"},
		{"18 14", "6.50", "that is the price on the board"},
	})
}
