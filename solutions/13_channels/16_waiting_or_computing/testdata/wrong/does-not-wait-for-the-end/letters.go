// Wrong: ReadAll returns while the goroutines are still at work.

package waitingorcomputing

import (
	"runtime"
	"sync"
)

// ReadAll returns the text of each photo.
func ReadAll(photos []string, allowed int, fetch func(photo string) []byte, read func(scan []byte) string) []string {
	texts := make([]string, len(photos))
	requests := make(chan struct{}, allowed)                 // the archive sets this limit
	processors := make(chan struct{}, runtime.GOMAXPROCS(0)) // and this computer the other one
	var wg sync.WaitGroup
	for i, photo := range photos {
		wg.Go(func() {
			requests <- struct{}{}
			scan := fetch(photo)
			<-requests

			processors <- struct{}{}
			texts[i] = read(scan)
			<-processors
		})
	}
	return texts
}
