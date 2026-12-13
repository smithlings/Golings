// `go f()` starts f in a new goroutine and returns at once. Nothing waits
// for it. When the function that started it returns, or main exits, the
// work may not have happened yet.
//
// sync.WaitGroup waits for a group of goroutines. Since Go 1.25, wg.Go
// starts the goroutine and tracks it in one call:
//
//	var wg sync.WaitGroup
//	for _, file := range files {
//		wg.Go(func() { compress(file) })
//	}
//	wg.Wait() // blocks until every compress call has returned
//
// TODO:
//  1. Run the exercise: NotifyAll returns before any email is sent.
//  2. Use a sync.WaitGroup and wg.Go so NotifyAll returns only after every
//     send has finished. Keep the sends concurrent.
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
