// Wrong: the letters arrive quickly, and a single goroutine reads them.

package waitingorcomputing

import "sync"

// ReadAll returns the text of each photo.
func ReadAll(photos []string, allowed int, fetch func(photo string) []byte, read func(scan []byte) string) []string {
	scans := make([][]byte, len(photos))
	requests := make(chan struct{}, allowed)
	var wg sync.WaitGroup
	for i, photo := range photos {
		wg.Go(func() {
			requests <- struct{}{}
			scans[i] = fetch(photo)
			<-requests
		})
	}
	wg.Wait()
	texts := make([]string, len(photos))
	for i, scan := range scans {
		texts[i] = read(scan)
	}
	return texts
}
