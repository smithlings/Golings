// Wrong: main has failed after a tenth of a second, and the class still waits until patience is over.

package tour

import (
	"context"
	"errors"
	"time"
)

// Mirror loads the tour from one server.
type Mirror func(ctx context.Context) (string, error)

// Load gets the tour from main, or from spare if main is slow or fails.
func Load(ctx context.Context, patience time.Duration, main, spare Mirror) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // whoever is still at work can stop

	type answer struct {
		tour string
		err  error
	}
	answers := make(chan answer, 2) // room for one that nobody waits for any more
	ask := func(m Mirror) {
		go func() {
			tour, err := m(ctx)
			answers <- answer{tour, err}
		}()
	}

	ask(main)
	waiting := 1 // for so many answers
	slow := time.After(patience)
	spareAsked := false
	var errs []error
	for waiting > 0 {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-slow:
			ask(spare)
			waiting++
		case a := <-answers:
			if a.err == nil {
				return a.tour, nil
			}
			errs = append(errs, a.err)
			waiting--
			if len(errs) == 1 && !spareAsked {
				waiting++ // the spare one is still to come
				spareAsked = true
				waiting--
				<-slow
				ask(spare)
				waiting++
				slow = nil
			}
		}
	}
	return "", errors.Join(errs...)
}
