// select waits on several channel operations and runs one that is
// ready. If several are ready, it picks one of them at random. The others are
// skipped:
//
//	select {
//	case row := <-primary:
//		show(row)
//	case row := <-replica:
//		show(row)
//	}
//
// The time package can give you a channel that receives once, after a
// duration, so a timer can sit among the cases like any other channel.
//
// When the test prints "deadlock: all goroutines in bubble are blocked",
// everything in it waits, and nobody is left to wake it.
//
// Ask yourself: If the message arrives first, what happens to the timer that
// was started?
//
// Done when: Lookup returns the answer as soon as it arrives, and returns
// ErrTimeout after the full timeout when no answer comes.
package selecttimeout

import (
	"errors"
	"time"
)

var ErrTimeout = errors.New("lookup timed out")

// Lookup waits for the first answer on answers, or gives up after timeout.
func Lookup(answers <-chan string, timeout time.Duration) (string, error) {
	select {
	case answer := <-answers:
		return answer, nil
	case <-time.After(timeout):
		return "", ErrTimeout
	}
}
