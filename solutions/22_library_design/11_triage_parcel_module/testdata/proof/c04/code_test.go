package c04

import (
	"testing"

	next "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c04/new"
	last "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c04/old"
)

// carrier accepts every order and answers the first two too late.
type carrier struct {
	remembers bool
	calls     int
	booked    []string
}

func (c *carrier) order(reference string, late error) error {
	c.calls++
	if !c.remembers || len(c.booked) == 0 {
		c.booked = append(c.booked, reference)
	}
	if c.calls <= 2 {
		return late
	}
	return nil
}

func TestTheCarrierDecides(t *testing.T) {
	c := carrier{}
	shop := last.Client{Carrier: func(o last.Order) error { return c.order(o.Reference, last.Late()) }}
	if err := shop.Book(t.Context(), last.Order{Reference: "A1"}); err == nil || len(c.booked) != 1 {
		t.Errorf("1.4.0: %v, booked %v", err, c.booked)
	}
	for remembers, want := range map[bool]int{true: 1, false: 3} {
		c := carrier{remembers: remembers}
		shop := next.Client{Carrier: func(o next.Order) error { return c.order(o.Reference, next.Late()) }}
		if err := shop.Book(t.Context(), next.Order{Reference: "A1"}); err != nil || len(c.booked) != want {
			t.Errorf("remembers %v: %v, booked %v, want %d", remembers, err, c.booked, want)
		}
	}
}
