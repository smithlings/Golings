// I AM NOT DONE

// `go f()` starts f in a new goroutine and returns at once.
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
//  1. Use a sync.WaitGroup and wg.Go so NotifyAll returns only after every
//     send has finished. Keep the sends concurrent.
//
// Ask yourself: If the sends ran one after another, what would a slow mail
// server do to the total time?
//
// Done when: NotifyAll returns only after every email has been sent, and the
// sends still run at the same time.
package waitgroup

// NotifyAll sends a notification to every user concurrently.
func NotifyAll(users []string, send func(user string)) {
	for _, user := range users {
		go send(user)
	}
}
