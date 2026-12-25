// Wrong: nobody stops the time.AfterFunc. After each good answer of main, the spare mirror is asked too, only later, when Load has long returned.

package tour

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Mirror func(ctx context.Context) (string, error)

type answer struct {
	tour string
	err  error
}

func Load(ctx context.Context, patience time.Duration, main, spare Mirror) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	answers := make(chan answer, 2)
	ask := func(m Mirror) {
		t, err := m(ctx)
		answers <- answer{t, err}
	}
	askSpare := sync.OnceFunc(func() { go ask(spare) })
	go ask(main)
	time.AfterFunc(patience, askSpare)
	var errs []error
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case a := <-answers:
			if a.err == nil {
				return a.tour, nil
			}
			errs = append(errs, a.err)
			if len(errs) == 2 {
				return "", errors.Join(errs...)
			}
			askSpare()
		}
	}
}
