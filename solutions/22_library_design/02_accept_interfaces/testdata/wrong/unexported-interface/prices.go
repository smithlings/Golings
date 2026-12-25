// Wrong: the interface lost its capital letter, and still hides the PriceList.

package acceptinterfaces

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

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

type catalog interface {
	Price(sku string) (cents int, ok bool)
	Len() int
}

// Load reads lines of the form "SKU,cents".
func Load(r io.Reader) (catalog, error) {
	p := &PriceList{cents: make(map[string]int)}
	sc := bufio.NewScanner(r)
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
