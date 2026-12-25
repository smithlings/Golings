package c02

import (
	"context"
	"time"
)

func Watch(ctx context.Context, beats <-chan struct{}, alarm func()) {
	go func() {
		for {
			select {
			case <-beats:
			case <-time.After(10 * time.Second):
				alarm()
				return
			case <-ctx.Done():
				return
			}
		}
	}()
}
