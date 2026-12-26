// A second mirror that helps out, and is left alone when all is well.
//
// The audio guides of a museum load a tour before the visitors walk off. Usually the main
// mirror has it for them in half a second. Now and then it is slow, or it is down, and then
// a school class stands in the hall and waits. There is a spare mirror. It is a small machine,
// and it could not serve all guides every morning.
//
// Both are a Mirror, a function that makes the request, checks the status and reads the body, as
// you did in this chapter. For now, Load asks only the main one.
//
// Several solutions are good. Fill in PREDICT.md first. The tests come in the
// order in which the parts are usually solved, so look at the first one that
// fails.
//
// Done when: Load
//
//   - asks the main mirror at once. It asks the spare one only when patience is over and
//     no answer has come, or as soon as the main one has failed. It asks each at most once.
//   - returns the first tour that arrives, at that moment, whichever Mirror it comes from. One
//     that fails does not stop the other one.
//   - returns an error that wraps the errors of both if neither has the tour, as soon as
//     that is known.
//   - returns the error of ctx at once when ctx ends, even if a mirror does not react to it.
//   - cancels the ctx of a request that is still running when it returns. No goroutine of
//     Load stays once its mirror has answered.
//
// The tests have a clock of their own, so an hour takes no time, and a return at the wrong
// moment is seen to the millisecond.
package tour

import (
	"context"
	"errors"
	"time"
)

// Mirror loads the tour from one server.
type Mirror func(ctx context.Context) (string, error)

// Load gets the tour from main, or from spare if main is slow or fails.
func Load(ctx context.Context, patience time.Duration, main, spare Mirror) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // whoever is still at work can stop

	type answer struct {
		tour string
		err  error
	}
	answers := make(chan answer, 2) // room for one that nobody waits for any more
	ask := func(m Mirror) {
		go func() {
			tour, err := m(ctx)
			answers <- answer{tour, err}
		}()
	}

	ask(main)
	waiting := 1 // for so many answers
	slow := time.After(patience)
	spareAsked := false
	var errs []error
	for waiting > 0 {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-slow:
		case a := <-answers:
			if a.err == nil {
				return a.tour, nil
			}
			errs = append(errs, a.err)
			waiting--
		}
		// Patience is over or a mirror has failed. Both are a reason to ask the spare one.
		if !spareAsked {
			ask(spare)
			spareAsked = true
			waiting++
		}
	}
	return "", errors.Join(errs...)
}
