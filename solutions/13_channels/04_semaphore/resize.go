// Starting one goroutine per item is cheap, but the work behind it may not
// be. A thousand image resizes at once can exhaust memory, and a thousand
// requests at once will get you rate limited.
//
// A send on a buffered channel blocks while the buffer is full, and a
// receive makes room again:
//
//	seats := make(chan int, 2)
//	seats <- 1 // fits
//	seats <- 2 // fits
//	seats <- 3 // blocks, the buffer is full
//	<-seats    // makes room, so the blocked send goes through
//
// Ask yourself: What does the buffer size limit, and what does it leave
// unlimited?
//
// Done when: ResizeAll resizes every image, with up to limit resizes, and
// never more, running at the same time.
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
