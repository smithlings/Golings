// I AM NOT DONE

// Accept interfaces, return concrete types. A parameter type is a demand on
// every caller: ask for a concrete type and they must have exactly that,
// even when the function uses only one of its methods. A result type is a
// limit on every caller: return an interface and they see only the
// methods it lists, and the rest of the value is out of reach without a
// type assertion. Interfaces belong to the code that uses them, so the
// caller, not the library, decides which small one it needs.
//
// Ask yourself: Which parameter type would force a caller to pass one exact
// concrete type?
//
// Done when: Load reads prices from a string, an HTTP body or a file and
// rejects a line without a comma, callers of Load can use every method of
// the PriceList it builds, such as Len and Price, and prices.go exports no
// interface.
package acceptinterfaces

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Catalog looks up prices.
type Catalog interface {
	Price(sku string) (cents int, ok bool)
}

// PriceList maps SKUs to prices in cents.
type PriceList struct {
	cents map[string]int
}

// Price returns the price of sku in cents.
func (p *PriceList) Price(sku string) (int, bool) {
	c, ok := p.cents[sku]
	return c, ok
}

// Len reports how many SKUs the list holds.
func (p *PriceList) Len() int { return len(p.cents) }

// Load reads lines of the form "SKU,cents".
func Load(f *os.File) (Catalog, error) {
	p := &PriceList{cents: make(map[string]int)}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		sku, cents, ok := strings.Cut(sc.Text(), ",")
		if !ok {
			return nil, fmt.Errorf("line %d: want SKU,cents", n)
		}
		c, err := strconv.Atoi(cents)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		p.cents[sku] = c
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read prices: %w", err)
	}
	return p, nil
}
