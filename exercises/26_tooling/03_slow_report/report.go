// I AM NOT DONE

// The nightly sales report took 2 seconds in March and takes minutes now
// that the shop has more customers. Guessing which function is slow is
// cheap and often wrong; measuring is cheap too. A CPU profile samples the
// running program and says where the time went. BenchmarkBuild in
// report_test.go runs Build on a month of rows. Run this inside the exercise
// folder:
//
//	go test -run '^$' -bench Build -cpuprofile cpu.out
//	go tool pprof -top cpu.out
//
// Profiling also leaves the compiled test there, a large file that ends in
// .test. pprof does not need it, and you can delete it. In pprof's list, flat is
// time spent in the function's own code and cum adds the functions it
// calls, so a function can sit high on cum while doing little itself.
//
// This is stage 1 of 2: find the function. The runner shows stage 2 after it.
//
// Done when: cpu.out next to this file is a CPU profile of BenchmarkBuild,
// and a file named ANSWER holds the name, and nothing else, of the function
// in this file with the most flat time while BenchmarkBuild runs Build. Keep
// the type Row as it is: stage 2 builds its own values of it.
package slowreport

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Row is one sale: "2026-03-14 cust-0042 SKU-881 1999".
type Row struct {
	Day      string
	Customer string
	SKU      string
	Cents    int
}

var rowPattern = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}) (cust-\d+) (SKU-\d+) (\d+)$`)

// Build parses lines and returns the report.
func Build(lines []string) (string, error) {
	rows, err := parse(lines)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "rows: %d\n", len(rows))
	fmt.Fprintf(&b, "customers: %d\n", len(customers(rows)))
	for _, s := range topSKUs(rows, 3) {
		fmt.Fprintf(&b, "%s %s\n", s.SKU, money(s.Cents))
	}
	return b.String(), nil
}

func parse(lines []string) ([]Row, error) {
	rows := make([]Row, 0, len(lines))
	for i, line := range lines {
		m := rowPattern.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("line %d: malformed row %q", i+1, line)
		}
		cents, err := strconv.Atoi(m[4])
		if err != nil {
			return nil, fmt.Errorf("line %d: amount: %w", i+1, err)
		}
		rows = append(rows, Row{Day: m[1], Customer: m[2], SKU: m[3], Cents: cents})
	}
	return rows, nil
}

// customers returns each customer once, in the order first seen.
func customers(rows []Row) []string {
	var out []string
	for _, r := range rows {
		if !known(out, r.Customer) {
			out = append(out, r.Customer)
		}
	}
	return out
}

func known(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// SKUTotal is the revenue of one SKU.
type SKUTotal struct {
	SKU   string
	Cents int
}

func topSKUs(rows []Row, n int) []SKUTotal {
	totals := make(map[string]int)
	for _, r := range rows {
		totals[r.SKU] += r.Cents
	}
	out := make([]SKUTotal, 0, len(totals))
	for sku, c := range totals {
		out = append(out, SKUTotal{sku, c})
	}
	slices.SortFunc(out, func(a, b SKUTotal) int {
		return cmp.Or(cmp.Compare(b.Cents, a.Cents), cmp.Compare(a.SKU, b.SKU))
	})
	return out[:min(n, len(out))]
}

func money(cents int) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}
