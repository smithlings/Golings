//go:build stage2

// Stage 2 of 2. Now make the report fast again. For 40,000 rows customers
// must take less time than parse, which runs a regexp on every row. Its
// signature stays, and it still returns each customer once, in the order
// first seen, because the mail merge reads that list from the top. Leave the
// rows it is given as they are.
//
// Then measure again, and write the new profile to another file, such as
// after.out, because stage 1 still reads cpu.out.

package slowreport

import (
	"slices"
	"testing"
	"time"
)

func TestCustomersOrder(t *testing.T) {
	for _, tt := range []struct{ in, want []string }{
		{nil, nil},
		{[]string{"zoe", "ada", "zoe", "bob", "ada"}, []string{"zoe", "ada", "bob"}},
		{[]string{"cust-2", "cust-10", "cust-1", "cust-10"}, []string{"cust-2", "cust-10", "cust-1"}},
	} {
		var rows []Row
		for i, name := range tt.in {
			rows = append(rows, Row{Customer: name, Cents: i})
		}
		before := slices.Clone(rows)
		if got := customers(rows); !slices.Equal(got, tt.want) {
			t.Errorf("customers of rows by %q = %q, want %q: each once, in the order first seen", tt.in, got, tt.want)
		}
		if !slices.Equal(rows, before) {
			t.Errorf("customers changed the rows it was given, by %q. topSKUs and the caller read them too", tt.in)
		}
	}
}

// TestCustomersIsCheap compares customers with parse on the same rows and the
// same machine, so a slow computer does not fail it. The gap is wide on both
// sides: a pass that does the same work for every row takes a fraction of
// parse's time, and the quadratic one takes many times as long. Only real
// time can show this. It tries three times, because another program can
// slow down one run.
func TestCustomersIsCheap(t *testing.T) {
	const n = 40_000
	lines := month(n)
	var parsing, counting time.Duration
	for range 3 {
		start := time.Now()
		rows, err := parse(lines)
		if err != nil {
			t.Fatal(err)
		}
		parsing = time.Since(start)
		start = time.Now()
		customers(rows)
		if counting = time.Since(start); counting < parsing {
			return
		}
	}
	t.Errorf("for %d rows customers took %v and parse %v, want customers to be the cheaper one. Its work per row still grows with the number of customers",
		n, counting.Round(time.Millisecond), parsing.Round(time.Millisecond))
}
