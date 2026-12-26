// Wrong: the first check comes a whole interval late.

package contextcancel

import (
	"context"
	"time"
)

// Poll calls ready every interval until it returns true or ctx is done.
func Poll(ctx context.Context, interval time.Duration, ready func() bool) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if ready() {
				return nil
			}
		}
	}
}
