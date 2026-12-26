package orders

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"slices"
	"testing"
)

func TestAllInOrder(t *testing.T) {
	var names []string
	for _, s := range All() {
		names = append(names, s.String())
	}
	want := []string{"pending", "paid", "shipped", "delivered", "refunded"}
	if !slices.Equal(names, want) {
		t.Errorf("All() names = %v, want %v", names, want)
	}
}

func TestAllIsComplete(t *testing.T) {
	// Every value that has a name must be listed. A status added to String
	// and forgotten in All fails here.
	n := 0
	for s := Status(0); s.String() != "unknown" && n < 100; s++ {
		n++
	}
	if got := len(All()); got != n {
		t.Errorf("All() lists %d statuses, but %d have a name", got, n)
	}
}

func TestAllIsACopy(t *testing.T) {
	a := All()
	a[0] = Delivered
	if All()[0] != Pending {
		t.Error("changing the slice from All changed the next call")
	}
}

func TestParse(t *testing.T) {
	for _, s := range All() {
		got, err := Parse(s.String())
		if err != nil || got != s {
			t.Errorf("Parse(%q) = %v, %v, want %v", s.String(), got, err, s)
		}
	}
	for _, bad := range []string{"lost", "", "Paid", "unknown"} {
		if got, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) = %v, want an error", bad, got)
		}
	}
}

func TestRefunded(t *testing.T) {
	if Refunded.CanCancel() {
		t.Error("a refunded order can be cancelled")
	}
	if !Paid.CanCancel() || Shipped.CanCancel() {
		t.Error("CanCancel changed for the old statuses")
	}
	if Status(4).String() != "refunded" || Status(5).String() != "unknown" {
		t.Errorf("String: Status(4) = %q, Status(5) = %q", Status(4), Status(5))
	}
}
