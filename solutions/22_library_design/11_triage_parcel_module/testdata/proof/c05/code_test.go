package c05

import (
	"fmt"
	"slices"
	"testing"

	next "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c05/new"
	last "github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/c05/old"
)

func TestSameNamesInAnotherOrder(t *testing.T) {
	prices := map[string]int{"Swift": 690, "Post": 450, "Van": 900}
	want := next.NewClient(prices).Carriers()
	if !slices.Equal(want, []string{"Post", "Swift", "Van"}) {
		t.Fatalf("new: %v", want)
	}
	orders := map[string]bool{}
	for range 5000 {
		got := last.NewClient(prices).Carriers()
		orders[fmt.Sprint(got)] = true
		if slices.Sort(got); !slices.Equal(got, want) {
			t.Fatalf("1.4.0 has other names: %v", got)
		}
	}
	if len(orders) < 2 {
		t.Errorf("1.4.0 always gave %v", orders)
	}
	if a, b := last.NewClient(nil).Carriers(), next.NewClient(nil).Carriers(); a != nil || b != nil {
		t.Errorf("without carriers: %#v and %#v", a, b)
	}
}
