package c07

import (
	"context"
	"errors"
	"time"
)

func Restart(ctx context.Context, send func(ctx context.Context, mast string) error) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	north := make(chan error)
	go func() { north <- send(ctx, "north") }()
	south := send(ctx, "south")
	return errors.Join(<-north, south)
}
