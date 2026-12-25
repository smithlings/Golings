// I AM NOT DONE

// An Example function in a _test.go file is documentation that cannot go
// stale. go doc and pkg.go.dev show it next to the name it documents,
// which they work out from the function's name: Example, then the type,
// an underscore and the method. go test runs it and compares what it
// prints with its // Output: comment. Without that comment it is compiled
// but never run, so nobody notices when it is wrong.
//
// This file is finished. The work is in example_test.go.
//
// Done when:
//
//   - go test runs ExampleParse, the example for Parse, and checks what it
//     prints.
//   - The String method of Money has its own example, run by go test, that
//     shows a negative amount.
//   - Each example fails when the code it documents breaks. check_test.go
//     tries that with a broken copy.
package money

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Money is an amount in the smallest unit of a currency, such as cents.
type Money struct {
	Cents    int64
	Currency string
}

var errFormat = errors.New(`want "<amount> <currency>", such as "12.50 EUR"`)

// Parse reads an amount with two decimals and a three-letter currency code.
func Parse(s string) (Money, error) {
	amount, cur, ok := strings.Cut(s, " ")
	whole, frac, ok2 := strings.Cut(amount, ".")
	if !ok || !ok2 || len(frac) != 2 || len(cur) != 3 {
		return Money{}, fmt.Errorf("parse %q: %w", s, errFormat)
	}
	n, err := strconv.ParseInt(whole+frac, 10, 64)
	if err != nil {
		return Money{}, fmt.Errorf("parse %q: %w", s, err)
	}
	return Money{Cents: n, Currency: cur}, nil
}

// String formats m as "EUR 12.50" or "EUR -0.05".
func (m Money) String() string {
	// Unsigned magnitude: -c overflows for the smallest int64.
	sign, c := "", uint64(m.Cents)
	if m.Cents < 0 {
		sign, c = "-", -uint64(m.Cents)
	}
	return fmt.Sprintf("%s %s%d.%02d", m.Currency, sign, c/100, c%100)
}
