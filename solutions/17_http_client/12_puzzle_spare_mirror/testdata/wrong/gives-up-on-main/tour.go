// Wrong: stops the main mirror when patience is over and starts again with the spare one. Main may have been nearly there.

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
	short, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	tour, err := main(short)
	if err == nil {
		return tour, nil
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	tour, err2 := spare(ctx)
	if err2 == nil {
		return tour, nil
	}
	return "", errors.Join(err, err2)
}
