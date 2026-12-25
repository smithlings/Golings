package parcel

import (
	"context"
	"errors"
)

func (c *Client) Book(ctx context.Context, o Order) error {
	return c.post(ctx, "/orders", o)
}

type Client struct {
	Carrier func(o Order) error
}

type Order struct{ Reference string }

var errTimeout = errors.New("no answer in time")

func (c *Client) post(ctx context.Context, path string, o Order) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return c.Carrier(o)
}

// Late is what a carrier returns that answers too late.
func Late() error { return errTimeout }
