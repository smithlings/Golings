// I AM NOT DONE

// Export turns order lines into batches for a payment provider, and it has
// a bug: every batch comes out as a copy of the last one. In a file this
// size, reading for the bug is slow. Shrink the file instead. Delete one
// function, branch or step at a time and rerun. If the bug survives, the
// cut was safe. If it vanishes, undo: that code is part of the cause. What
// is left is a reproduction short enough to read at a glance and to paste
// into a bug report. Do not fix the bug, and keep Export's signature.
//
// TODO:
//  1. Answer the questions in PREDICT.md. The tests will not run until you do.
//  2. Cut the .go files here to 25 lines of code or fewer (comments and blank
//     lines do not count) while TestReproductionStillFails keeps passing.
package minimiserepro

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Order is one line of the nightly export: "id,customer,amount_cents".
type Order struct {
	ID       string
	Customer string
	Cents    int
}

// maxCents is the largest amount the provider accepts in one payment.
const maxCents = 10_000_000

// Export parses lines, drops the invalid and duplicate ones, sorts what is
// left by ID and returns the IDs in batches of size.
func Export(lines []string, size int) [][]string {
	if size <= 0 {
		return nil
	}
	orders := parseAll(lines)
	orders = valid(orders)
	orders = dedupe(orders)
	slices.SortFunc(orders, func(a, b Order) int { return cmp.Compare(a.ID, b.ID) })
	return batch(ids(orders), size)
}

func parseAll(lines []string) []Order {
	var orders []Order
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		o, err := parse(line)
		if err != nil {
			continue
		}
		orders = append(orders, o)
	}
	return orders
}

func parse(line string) (Order, error) {
	fields := strings.Split(line, ",")
	if len(fields) != 3 {
		return Order{}, fmt.Errorf("want 3 fields, got %d", len(fields))
	}
	cents, err := strconv.Atoi(strings.TrimSpace(fields[2]))
	if err != nil {
		return Order{}, fmt.Errorf("amount: %w", err)
	}
	return Order{
		ID:       strings.TrimSpace(fields[0]),
		Customer: normalise(fields[1]),
		Cents:    cents,
	}, nil
}

// normalise collapses runs of spaces and title-cases each word, so that
// "acme  ltd" and "ACME Ltd" are the same customer.
func normalise(name string) string {
	words := strings.Fields(name)
	for i, w := range words {
		r := []rune(strings.ToLower(w))
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

func valid(orders []Order) []Order {
	var out []Order
	for _, o := range orders {
		switch {
		case o.ID == "":
		case !isDigits(o.ID):
		case o.Customer == "":
		case o.Cents <= 0, o.Cents > maxCents:
		default:
			out = append(out, o)
		}
	}
	return out
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// dedupe keeps the first order for each ID. It filters in place, so kept
// shares the backing array of orders.
func dedupe(orders []Order) []Order {
	seen := make(map[string]bool, len(orders))
	kept := orders[:0]
	for _, o := range orders {
		if seen[o.ID] {
			continue
		}
		seen[o.ID] = true
		kept = append(kept, o)
	}
	return kept
}

func ids(orders []Order) []string {
	out := make([]string, 0, len(orders))
	for _, o := range orders {
		out = append(out, o.ID)
	}
	return out
}

// batch splits ids into groups of size. The last group may be shorter.
func batch(ids []string, size int) [][]string {
	var batches [][]string
	current := make([]string, 0, size)
	for _, id := range ids {
		current = append(current, id)
		if len(current) == size {
			batches = append(batches, current)
			current = current[:0]
		}
	}
	if len(current) > 0 {
		batches = append(batches, current)
	}
	return batches
}

// Total returns the sum of the amounts in orders, for the report footer.
func Total(orders []Order) int {
	sum := 0
	for _, o := range orders {
		sum += o.Cents
	}
	return sum
}
