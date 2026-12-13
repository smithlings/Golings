// Starting one goroutine per item is cheap, but the work behind it may not
// be. A thousand image resizes at once can exhaust memory, and a thousand
// requests at once will get you rate limited.
//
// A buffered channel of capacity n works as a semaphore. Sending takes a
// slot and blocks while all n are taken. Receiving gives the slot back:
//
//	slots := make(chan struct{}, 3) // at most 3 at once
//	wg.Go(func() {
//		slots <- struct{}{}        // acquire
//		defer func() { <-slots }() // release
//		download(url)
//	})
//
// struct{} takes no memory. The channel only counts slots.
//
// TODO:
//  1. Run the exercise: all the resizes run at the same time.
//  2. Use a buffered channel so at most `limit` resizes run at once.
package semaphore

import "sync"

// ResizeAll resizes every image, running at most limit at a time.
func ResizeAll(images []string, limit int, resize func(image string)) {
	slots := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for _, image := range images {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			resize(image)
		})
	}
	wg.Wait()
}
