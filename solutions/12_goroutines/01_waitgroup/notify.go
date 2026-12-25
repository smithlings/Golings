// A goroutine is a function call that runs on its own while the rest of the
// program goes on. `go f()` starts f in a new one and returns at once. Several can
// run at the very same time. When main returns, the program ends, and all of them
// with it.
//
// The function that starts a goroutine gets no signal when it finishes.
// The sync package has a type for waiting on a group of goroutines:
//
//	var wg sync.WaitGroup
//	wg.Go(func() { ... }) // starts a goroutine that belongs to the group
//	wg.Wait()             // waits until all of them have finished
//
// Ask yourself: If the sends ran one after another, what would a slow mail
// server do to the total time?
//
// Done when: NotifyAll returns only after every email has been sent, and the
// sends still run at the same time.
package waitgroup

import "sync"

// NotifyAll sends a notification to every user concurrently.
func NotifyAll(users []string, send func(user string)) {
	var wg sync.WaitGroup
	for _, user := range users {
		wg.Go(func() { send(user) })
	}
	wg.Wait()
}
