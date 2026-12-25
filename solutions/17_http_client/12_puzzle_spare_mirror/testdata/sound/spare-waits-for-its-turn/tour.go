// Sound: each mirror has a goroutine. That of the spare one waits first, for the end of patience or for a failure of main, whichever comes first. Load itself only reads two answers.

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
	defer cancel()

	type answer struct {
		tour string
		err  error
	}
	answers := make(chan answer, 2)
	mainFailed := make(chan struct{})
	go func() {
		tour, err := main(ctx)
		if err != nil {
			close(mainFailed)
		}
		answers <- answer{tour, err}
	}()
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-mainFailed:
		case <-time.After(patience):
		}
		tour, err := spare(ctx)
		answers <- answer{tour, err}
	}()

	var errs []error
	for range 2 {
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
