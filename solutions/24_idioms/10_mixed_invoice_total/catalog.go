package invoice

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// Catalog holds the price of each SKU in cents. The zero Catalog is empty
// and ready to use.
type Catalog struct {
	prices map[string]int
}

// Set records the price of sku. A price below zero is an error; a price of
// zero is allowed, for free samples.
func (c *Catalog) Set(sku string, cents int) error {
	if sku == "" {
		return errors.New("empty SKU")
	}
	if cents < 0 {
		return fmt.Errorf("%s: negative price %d", sku, cents)
	}
	if c.prices == nil {
		c.prices = make(map[string]int)
	}
	c.prices[sku] = cents
	return nil
}

// Price reports the price of sku, and whether the catalog has it.
func (c *Catalog) Price(sku string) (int, bool) {
	cents, ok := c.prices[sku]
	return cents, ok
}

// SKUs returns every SKU in the catalog, sorted.
func (c *Catalog) SKUs() []string {
	return slices.Sorted(maps.Keys(c.prices))
}

// ReadCatalog reads a price list with one "SKU PRICE" per line, such as
// "MUG-01 12.00". Blank lines and lines starting with # are skipped.
func ReadCatalog(r io.Reader) (*Catalog, error) {
	var c Catalog
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		sku, price, ok := strings.Cut(text, " ")
		if !ok {
			return nil, fmt.Errorf("catalog line %d: %q has no price", n, text)
		}
		cents, err := parseCents(strings.TrimSpace(price))
		if err != nil {
			return nil, fmt.Errorf("catalog line %d: %w", n, err)
		}
		if err := c.Set(sku, cents); err != nil {
			return nil, fmt.Errorf("catalog line %d: %w", n, err)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read catalog: %w", err)
	}
	return &c, nil
}
