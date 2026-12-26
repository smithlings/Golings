// Wrong: one number for both, and it is the one of the archive.

package waitingorcomputing

import (
	"sync"
)

// ReadAll returns the text of each photo.
func ReadAll(photos []string, allowed int, fetch func(photo string) []byte, read func(scan []byte) string) []string {
	texts := make([]string, len(photos))
	next := make(chan int)
	var wg sync.WaitGroup
	for range allowed {
		wg.Go(func() {
			for i := range next {
				texts[i] = read(fetch(photos[i]))
			}
		})
	}
	for i := range photos {
		next <- i
	}
	close(next)
	wg.Wait()
	return texts
}
