// Wrong: looks at ctx only between sleeps, so it ends up to one interval late.

package contextcancel

import (
	"context"
	"time"
)

// Poll calls ready every interval until it returns true or ctx is done.
func Poll(ctx context.Context, interval time.Duration, ready func() bool) error {
	for {
		if ready() {
			return nil
		}
		time.Sleep(interval)
		if err := ctx.Err(); err != nil {
			return err
		}
	}
}
