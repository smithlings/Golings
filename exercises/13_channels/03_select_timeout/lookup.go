// I AM NOT DONE

// select waits on several channel operations and runs the first one that
// is ready. With time.After as one of the cases, it becomes a timeout:
//
//	select {
//	case msg := <-inbox:
//		handle(msg)
//	case <-time.After(30 * time.Second):
//		return errors.New("no message in 30s")
//	}
//
// time.After returns a channel that receives once, after the duration.
//
// Ask yourself: If the message arrives first, what happens to the timer that
// time.After started?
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
	return <-answers, nil
}
