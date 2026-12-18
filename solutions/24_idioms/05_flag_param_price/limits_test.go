package price

import (
	"math"
	"strconv"
	"testing"
)

// The most negative amount has no positive counterpart, so negating it
// overflows. It must still format as a negative amount.
func TestMostNegativeAmount(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Skip("the expected text is for 64-bit ints")
	}
	got := ReportCell(math.MinInt64)
	if want := "-92,233,720,368,547,758.08"; got != want {
		t.Errorf("ReportCell(math.MinInt64) = %q, want %q", got, want)
	}
}
