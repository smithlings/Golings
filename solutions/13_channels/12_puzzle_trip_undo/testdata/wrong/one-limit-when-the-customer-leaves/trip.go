// Wrong: the steps after an Undo that hangs get no chance.

package tripundo

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
)

// Step is one part of a trip. Undo takes back what Do has booked.
type Step struct {
	Name string
	Do   func(ctx context.Context) error
	Undo func(ctx context.Context) error
}

func Book(ctx context.Context, steps []Step) error {
	for i, step := range steps {
		if err := ctx.Err(); err != nil {
			short, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			errs := []error{fmt.Errorf("the customer has left: %w", err)}
			for _, done := range slices.Backward(steps[:i]) {
				if err := done.Undo(short); err != nil {
					errs = append(errs, fmt.Errorf("%s is still booked: %w", done.Name, err))
				}
			}
			return errors.Join(errs...)
		}
		if err := step.Do(ctx); err != nil {
			return errors.Join(fmt.Errorf("%s: %w", step.Name, err), undo(ctx, steps[:i]))
		}
	}
	return nil
}

func undo(ctx context.Context, booked []Step) error {
	var errs []error
	for _, step := range slices.Backward(booked) {
		if err := undoOne(ctx, step); err != nil {
			errs = append(errs, fmt.Errorf("%s is still booked: %w", step.Name, err))
		}
	}
	return errors.Join(errs...)
}

func undoOne(ctx context.Context, step Step) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	return step.Undo(ctx)
}
