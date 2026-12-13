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
// TODO:
//  1. Run the exercise: Lookup blocks forever when the DNS answer never
//     comes.
//  2. Use select so Lookup returns ErrTimeout once `timeout` has passed.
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
