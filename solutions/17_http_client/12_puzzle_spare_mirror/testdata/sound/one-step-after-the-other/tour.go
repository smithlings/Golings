// Sound: no loop: first only main, then both. Longer, but it reads like the time line, and no variable has to remember whether the spare one was asked.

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
	var errs []error
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(patience):
	case a := <-answers:
		if a.err == nil {
			return a.tour, nil
		}
		errs = append(errs, a.err)
	}

	ask(spare)
	for len(errs) < 2 {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case a := <-answers:
			if a.err == nil {
				return a.tour, nil
			}
			errs = append(errs, a.err)
		}
	}
	return "", errors.Join(errs...)
}
