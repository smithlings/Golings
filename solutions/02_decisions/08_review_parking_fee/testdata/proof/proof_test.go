package proof

import (
	"testing"

	parking "github.com/smithlings/golings/solutions/02_decisions/08_review_parking_fee/testdata/after"
)

func TestWhatTheKeySays(t *testing.T) {
	if got := parking.Fee(40, 19, ""); got != 300 {
		t.Errorf("40 minutes in the evening cost %d", got)
	}
	if got := parking.Fee(180, 10, "50"); got != 450 {
		t.Errorf("a card with 50 per cent: %d", got)
	}
	fee, percent := 450, 50
	if fee-fee/100*percent != 250 || fee-fee*percent/100 != 225 {
		t.Error("the numbers in the key are wrong")
	}
	for _, full := range []int{200, 300, 1200} {
		if full/100*33 != full*33/100 {
			t.Errorf("%d is not right either way", full)
		}
	}
	if got := parking.Fee(5, 19, ""); got != 0 {
		t.Errorf("5 minutes in the evening cost %d", got)
	}
}
