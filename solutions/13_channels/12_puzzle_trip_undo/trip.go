// A travel office books a trip in steps: the flight, the hotel, a car. Each step asks another
// company, and any of them can say no. Last month a customer had no flight and paid for the
// hotel all the same.
//
// This is a puzzle. Fill in PREDICT.md first. The first failing test is the next small step.
//
// Done when: Book books the whole trip or nothing.
//
//   - Book calls Do of each Step in order. If all are done, it returns nil, also when the
//     customer has left meanwhile.
//   - A Do that returns an error has booked nothing. Then no further step starts, and
//     everything that is booked is undone, the last step first.
//   - The ctx of Book is over when the customer closes the page. No step starts after that,
//     and what is booked is undone here too.
//   - An Undo can fail, and it can hang until its ctx is over. No Undo gets more than 10
//     seconds, and every step gets its chance. The log of the companies needs the values
//     in ctx, such as the trip number, for Do and for Undo.
//   - The error wraps the reason and the error of each Undo that failed. The reason is what Do
//     returned, or the error of ctx when that kept the next step from starting. It names the step
//     that said no and the steps that are still booked, so that somebody can call there. It
//     names no step that was undone.
//   - A Do that panics is a bug, and Book does not have to deal with it.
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

// Book books all steps or none.
func Book(ctx context.Context, steps []Step) error {
	for i, step := range steps {
		if err := ctx.Err(); err != nil {
			return errors.Join(fmt.Errorf("the customer has left: %w", err), undo(ctx, steps[:i]))
		}
		if err := step.Do(ctx); err != nil {
			return errors.Join(fmt.Errorf("%s: %w", step.Name, err), undo(ctx, steps[:i]))
		}
	}
	return nil
}

// undo takes back all booked steps and returns an error for each that is still booked.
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
	// The customer may have left already, and we clean up all the same.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	return step.Undo(ctx)
}
