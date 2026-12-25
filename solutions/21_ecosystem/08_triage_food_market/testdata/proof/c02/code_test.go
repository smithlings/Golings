package c02

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

type Stall struct {
	Name   string   `json:"name"`
	Offers []string `json:"offers"`
}

func TestStallWithoutOffers(t *testing.T) {
	got := loadStall(t, "Strawberries")
	want := Stall{Name: "Strawberries", Offers: []string{}}
	if diff := cmp.Diff(want, got, cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("stall mismatch (-want +got):\n%s", diff)
	}
}
