// A goroutine blocked forever on a send is a leak. The garbage collector
// never frees it or anything it references. In a server, each request
// leaks a few more until the process runs out of memory.
//
// A goroutine that is still busy with work nobody wants is not a leak, but it
// costs almost as much: it holds a connection until the slowest mirror has
// answered. You start it, so you also decide what ends it:
//
//	ctx, cancel := context.WithCancel(parent)
//	cancel() // ends ctx, and every context made from it
//
// Ask yourself: Which goroutines are still running after Fastest returns, and
// what is each of them waiting for?
//
// Done when:
//
//   - Fastest returns the first file that a mirror delivers. A mirror that
//     fails first does not win.
//   - If every mirror fails, the error wraps the error of each one. With no
//     mirrors at all, Fastest returns an error.
//   - When Fastest returns, the ctx of every fetch that is still running is
//     cancelled.
//   - No goroutine that Fastest started stays blocked after that.
//   - When the caller cancels ctx, Fastest returns an error and does not hang.
package goroutineleak

import (
	"context"
	"errors"
	"fmt"
)

// Fastest asks every mirror for the file and returns the first good reply.
func Fastest(ctx context.Context, mirrors []string, fetch func(ctx context.Context, mirror string) (string, error)) (string, error) {
	if len(mirrors) == 0 {
		return "", errors.New("no mirrors to ask")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type reply struct {
		file string
		err  error
	}
	replies := make(chan reply, len(mirrors)) // room for the losers too
	for _, mirror := range mirrors {
		go func() {
			file, err := fetch(ctx, mirror)
			if err != nil {
				err = fmt.Errorf("mirror %s: %w", mirror, err)
			}
			replies <- reply{file, err}
		}()
	}

	var errs []error
	for range mirrors {
		select {
		case r := <-replies:
			if r.err == nil {
				return r.file, nil
			}
			errs = append(errs, r.err)
		case <-ctx.Done(): // the caller has given up
			return "", context.Cause(ctx)
		}
	}
	return "", errors.Join(errs...)
}
