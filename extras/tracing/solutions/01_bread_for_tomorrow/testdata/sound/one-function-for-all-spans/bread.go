// Sound: one function begins and ends every span, and the work is a function value.

package bread

import (
	"context"
	"errors"
	"fmt"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// ErrFull is the answer of an oven that has no room left. Other errors are of another kind.
var ErrFull = errors.New("the oven is full")

// Store is the program that knows orders and ovens.
type Store interface {
	// Orders returns how many loaves each customer of a shop wants.
	Orders(ctx context.Context, shop string) ([]int, error)
	// Reserve takes room in an oven for that many loaves.
	Reserve(ctx context.Context, oven, loaves int) error
}

const ovens = 2

// Plan reserves an oven for the orders of a shop and returns the number of loaves.
func Plan(ctx context.Context, tracer trace.Tracer, store Store, shop string) (loaves int, err error) {
	err = within(ctx, tracer, "plan bread", func(ctx context.Context) error {
		var orders []int
		err := within(ctx, tracer, "read orders", func(ctx context.Context) (err error) {
			orders, err = store.Orders(ctx, shop)
			return err
		})
		if err != nil {
			return fmt.Errorf("plan bread for %s: %w", shop, err)
		}
		sum := 0
		for _, n := range orders {
			sum += n
		}
		if sum == 0 {
			return nil
		}
		err = within(ctx, tracer, "reserve oven", func(ctx context.Context) error {
			for oven := 1; oven <= ovens; oven++ {
				if err := store.Reserve(ctx, oven, sum); !errors.Is(err, ErrFull) {
					return err
				}
			}
			return ErrFull
		})
		if err != nil {
			return fmt.Errorf("plan bread for %s: %w", shop, err)
		}
		loaves = sum
		return nil
	})
	return loaves, err
}

// within runs work in a span of its own.
func within(ctx context.Context, tracer trace.Tracer, name string, work func(ctx context.Context) error) error {
	ctx, span := tracer.Start(ctx, name)
	defer span.End()
	err := work(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	return err
}
