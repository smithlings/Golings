// Wrong: ends the spans before each return. A panic goes past all of them.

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
func Plan(ctx context.Context, tracer trace.Tracer, store Store, shop string) (int, error) {
	ctx, span := tracer.Start(ctx, "plan bread")

	orders, err := readOrders(ctx, tracer, store, shop)
	if err != nil {
		span.SetStatus(codes.Error, err.Error())
		span.End()
		return 0, fmt.Errorf("plan bread for %s: %w", shop, err)
	}
	loaves := 0
	for _, n := range orders {
		loaves += n
	}
	if loaves == 0 {
		span.End()
		return 0, nil
	}
	if err := reserveOven(ctx, tracer, store, loaves); err != nil {
		span.SetStatus(codes.Error, err.Error())
		span.End()
		return 0, fmt.Errorf("plan bread for %s: %w", shop, err)
	}
	span.End()
	return loaves, nil
}

func readOrders(ctx context.Context, tracer trace.Tracer, store Store, shop string) ([]int, error) {
	ctx, span := tracer.Start(ctx, "read orders")
	orders, err := store.Orders(ctx, shop)
	if err != nil {
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
	return orders, err
}

// reserveOven takes the first oven with room.
func reserveOven(ctx context.Context, tracer trace.Tracer, store Store, loaves int) error {
	ctx, span := tracer.Start(ctx, "reserve oven")
	for oven := 1; oven <= ovens; oven++ {
		err := store.Reserve(ctx, oven, loaves)
		if err == nil {
			span.End()
			return nil
		}
		if !errors.Is(err, ErrFull) {
			span.SetStatus(codes.Error, err.Error())
			span.End()
			return err
		}
	}
	span.SetStatus(codes.Error, ErrFull.Error())
	span.End()
	return ErrFull
}
