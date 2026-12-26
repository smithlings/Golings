// Sound: the import is a function of its own. The context of the group ends with that function, and the mail cannot get hold of it.

package nightly

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

// Supplier is a firm whose price list is fetched every night.
type Supplier struct {
	Name string
	URL  string
}

// Price is one line of a price list.
type Price struct {
	Supplier string
	Article  string
	Cents    int
}

// Store keeps the prices for the tills.
type Store interface {
	SavePrices(ctx context.Context, prices []Price) error
}

// Job is the nightly price import.
type Job struct {
	Suppliers []Supplier
	Source    Source
	Store     Store
	Mailer    Mailer
	Office    string // the address that gets the summary
}

// Run imports all price lists, eight at a time, and mails the summary.
func (j *Job) Run(ctx context.Context) error {
	lists, err := j.importAll(ctx)
	if err != nil {
		return fmt.Errorf("import prices: %w", err)
	}
	if err := j.sendSummary(ctx, lists); err != nil {
		return fmt.Errorf("send summary: %w", err)
	}
	return nil
}

func (j *Job) importAll(ctx context.Context) ([][]Price, error) {
	lists := make([][]Price, len(j.Suppliers))
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(8)
	for i, s := range j.Suppliers {
		g.Go(func() error {
			prices, err := load(ctx, j.Source, s)
			if err != nil {
				return fmt.Errorf("load %s: %w", s.Name, err)
			}
			if err := j.Store.SavePrices(ctx, prices); err != nil {
				return fmt.Errorf("save %s: %w", s.Name, err)
			}
			lists[i] = prices
			return nil
		})
	}
	return lists, g.Wait()
}
