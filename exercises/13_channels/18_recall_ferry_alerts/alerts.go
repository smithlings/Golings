// I AM NOT DONE

// The screens in a ferry terminal show what has changed today. Each harbour sends its notices on
// a channel of its own, and Lines turns them into lines for the screen.
//
// It ran for a week without a problem. On the first day with a storm all screens went black.
// An idea from an earlier chapter is wrong somewhere in this code.
//
// Done when:
//
//   - Lines(ctx, harbours...) returns a channel with the lines for the notices of all harbours.
//     The notices of one harbour keep their order.
//   - A Delay gives "10:15 Hull: 20 minutes late", and a Cancellation gives "10:15 Hull:
//     cancelled". The first two words come from the Ferry in the notice. A Delay of less than 5
//     minutes gives no line.
//   - Harbours send more kinds of Notice than these two, and there will be new ones. A kind that
//     the screen does not know gives no line.
//   - The channel is closed when all harbours have closed theirs, or when ctx ends. Nothing
//     keeps running after that.
package alerts

import (
	"context"
	"fmt"
	"sync"
)

// Notice is one message from a harbour about one ferry.
type Notice interface {
	Name() string // of the ferry, such as "10:15 Hull"
}

// Ferry is part of each notice.
type Ferry struct{ Time, To string }

// Name returns the time and the harbour that the ferry goes to.
func (f Ferry) Name() string { return f.Time + " " + f.To }

// Delay says that a ferry leaves later.
type Delay struct {
	Ferry
	Minutes int
}

// Cancellation says that a ferry does not leave at all.
type Cancellation struct {
	Ferry
	Reason string
}

// Lines returns the lines for the screen.
func Lines(ctx context.Context, harbours ...<-chan Notice) <-chan string {
	lines := make(chan string)
	var wg sync.WaitGroup
	for _, notices := range harbours {
		wg.Go(func() { forward(ctx, notices, lines) })
	}
	go func() {
		wg.Wait()
		close(lines)
	}()
	return lines
}

func forward(ctx context.Context, notices <-chan Notice, lines chan<- string) {
	for {
		select {
		case n, ok := <-notices:
			if !ok {
				return
			}
			if small(n) {
				continue
			}
			text := line(n)
			if text == "" {
				continue
			}
			select {
			case lines <- text:
			case <-ctx.Done():
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

// small reports whether a delay is too short for the screen.
func small(n Notice) bool {
	return n.(Delay).Minutes < 5
}

// line returns the text for a notice, or "" when there is nothing to show.
func line(n Notice) string {
	switch n := n.(type) {
	case Delay:
		return fmt.Sprintf("%s: %d minutes late", n.Name(), n.Minutes)
	case Cancellation:
		return n.Name() + ": cancelled"
	default:
		return ""
	}
}
