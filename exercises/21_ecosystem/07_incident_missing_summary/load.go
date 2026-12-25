package nightly

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

// Source fetches the price list of a supplier. The caller closes it.
type Source interface {
	Fetch(ctx context.Context, url string) (io.ReadCloser, error)
}

// load reads one price list. Each line is an article and a price in cents,
// separated by a semicolon.
func load(ctx context.Context, src Source, s Supplier) ([]Price, error) {
	body, err := src.Fetch(ctx, s.URL)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	r := csv.NewReader(body)
	r.Comma = ';'
	r.FieldsPerRecord = 2
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	prices := make([]Price, 0, len(rows))
	for _, row := range rows {
		cents, err := strconv.Atoi(row[1])
		if err != nil {
			return nil, fmt.Errorf("price of %s: %w", row[0], err)
		}
		prices = append(prices, Price{Supplier: s.Name, Article: row[0], Cents: cents})
	}
	return prices, nil
}
