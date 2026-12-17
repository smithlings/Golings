// I AM NOT DONE

// Starting one goroutine per item is cheap, but the work behind it may not
// be. A thousand image resizes at once can exhaust memory, and a thousand
// requests at once will get you rate limited.
//
// A buffered channel of capacity n works as a semaphore. Sending takes a
// slot and blocks while all n are taken. Receiving gives the slot back:
//
//	seats := make(chan struct{}, 2)
//	seats <- struct{}{} // fits
//	seats <- struct{}{} // fits
//	seats <- struct{}{} // blocks, the buffer is full
//	<-seats             // frees a seat, so the blocked send goes through
//
// struct{} takes no memory. The channel only counts slots, so a goroutine
// can take one before its work and give it back after.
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
	var wg sync.WaitGroup
	for _, image := range images {
		wg.Go(func() {
			resize(image)
		})
	}
	wg.Wait()
}
