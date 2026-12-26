// Wrong: marks the span as soon as one oven is full, although the next one has room.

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
	ctx, span := tracer.Start(ctx, "plan bread")
	defer func() { end(span, err) }()

	orders, err := readOrders(ctx, tracer, store, shop)
	if err != nil {
		return 0, fmt.Errorf("plan bread for %s: %w", shop, err)
	}
	for _, n := range orders {
		loaves += n
	}
	if loaves == 0 {
		return 0, nil
	}
	if err := reserveOven(ctx, tracer, store, loaves); err != nil {
		return 0, fmt.Errorf("plan bread for %s: %w", shop, err)
	}
	return loaves, nil
}

// end tells the span how its work went. Deferred, it runs on every way out.
func end(span trace.Span, err error) {
	if err != nil {
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}

func readOrders(ctx context.Context, tracer trace.Tracer, store Store, shop string) (orders []int, err error) {
	ctx, span := tracer.Start(ctx, "read orders")
	defer func() { end(span, err) }()
	return store.Orders(ctx, shop)
}

// reserveOven takes the first oven with room.
func reserveOven(ctx context.Context, tracer trace.Tracer, store Store, loaves int) (err error) {
	ctx, span := tracer.Start(ctx, "reserve oven")
	defer func() { end(span, err) }()
	for oven := 1; oven <= ovens; oven++ {
		err := store.Reserve(ctx, oven, loaves)
		if err != nil {
			span.SetStatus(codes.Error, err.Error())
		}
		if !errors.Is(err, ErrFull) {
			return err // nil, or an error that the next oven would not change
		}
	}
	return ErrFull
}
