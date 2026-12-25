// I AM NOT DONE

// This asks several mirrors of a package index for the same file at once
// and returns the first successful answer, so one slow mirror does not slow
// the caller down. The program calls it for every request it serves, and
// runs for weeks. An idea from an earlier chapter is wrong in this code.
//
// Done when: FirstReply returns the answer of the first mirror to succeed,
// skipping mirrors that fail, or an error when every mirror fails; and no
// goroutine it started is left blocked once it has returned.
package mirror

import (
	"context"
	"errors"

	"golang.org/x/sync/errgroup"
)

type reply struct {
	body string
	err  error
}

// FirstReply calls get for every mirror and returns the first body.
func FirstReply(ctx context.Context, mirrors []string, get func(ctx context.Context, mirror string) (string, error)) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	replies := make(chan reply)
	var g errgroup.Group
	for _, m := range mirrors {
		g.Go(func() error {
			body, err := get(ctx, m)
			replies <- reply{body, err}
			return nil
		})
	}

	var errs []error
	for range mirrors {
		r := <-replies
		if r.err == nil {
			return r.body, nil
		}
		errs = append(errs, r.err)
	}
	return "", errors.Join(errs...)
}
