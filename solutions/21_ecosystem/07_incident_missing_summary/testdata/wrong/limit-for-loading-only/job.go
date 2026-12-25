// Wrong: eight at a time holds for the loading only. When the store is slow, the prices of all suppliers are saved at once.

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
	lists := make([][]Price, len(j.Suppliers))
	g, groupCtx := errgroup.WithContext(ctx)
	places := make(chan struct{}, 8)
	for i, s := range j.Suppliers {
		g.Go(func() error {
			select {
			case places <- struct{}{}:
			case <-groupCtx.Done():
				return groupCtx.Err()
			}
			prices, err := load(groupCtx, j.Source, s)
			<-places
			if err != nil {
				return fmt.Errorf("load %s: %w", s.Name, err)
			}
			if err := j.Store.SavePrices(groupCtx, prices); err != nil {
				return fmt.Errorf("save %s: %w", s.Name, err)
			}
			lists[i] = prices
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return fmt.Errorf("import prices: %w", err)
	}
	if err := j.sendSummary(ctx, lists); err != nil {
		return fmt.Errorf("send summary: %w", err)
	}
	return nil
}
