// I AM NOT DONE

// Ticket 1187, from the purchasing office, on Thursday:
//
//	Since Monday we no longer get the mail that sums up the price import of
//	the night. The new prices are in the tills every morning, and they are
//	right. Is something wrong with our mailbox?
//
// The colleague on call has collected what is known in nightly.log. Read the
// log and the code, and fill in PREDICT.md first.
//
// Done when: Run, on a Job,
//
//   - loads the price list of each Supplier from the Source, puts each Price
//     into the Store, and then sends one Mail to the Office through the Mailer.
//   - works on eight suppliers at a time, as long as there are that many. The work on a
//     supplier ends when its prices are saved.
//   - stops the others at once, also in the middle of saving, when a Source or the
//     Store returns an error. It then returns that error and sends no mail.
//   - ends early when ctx does, also while the mail is on its way. That mail is
//     then not sent, and the error wraps the one from ctx.
//   - gives the mail provider 30 seconds.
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
	if err := g.Wait(); err != nil {
		return fmt.Errorf("import prices: %w", err)
	}
	if err := j.sendSummary(ctx, lists); err != nil {
		return fmt.Errorf("send summary: %w", err)
	}
	return nil
}
