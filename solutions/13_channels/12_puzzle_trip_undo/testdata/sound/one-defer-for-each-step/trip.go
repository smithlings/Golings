// Sound: every booked step defers its own undo, and Go runs them backwards.

package tripundo

import (
	"context"
	"fmt"
	"time"
)

// Step is one part of a trip. Undo takes back what Do has booked.
type Step struct {
	Name string
	Do   func(ctx context.Context) error
	Undo func(ctx context.Context) error
}

func Book(ctx context.Context, steps []Step) (err error) {
	for _, step := range steps {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("nobody is waiting any more: %w", err)
		}
		if err := step.Do(ctx); err != nil {
			return fmt.Errorf("%s said no: %w", step.Name, err)
		}
		defer func() {
			if err == nil {
				return
			}
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			if stuck := step.Undo(ctx); stuck != nil {
				err = fmt.Errorf("%w; %s is still booked: %w", err, step.Name, stuck)
			}
		}()
	}
	return nil
}
