// Wrong: the errors of the other mirrors are lost.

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
		r := <-replies
		if r.err == nil {
			return r.file, nil
		}
		errs = []error{r.err}
	}
	return "", errors.Join(errs...)
}
