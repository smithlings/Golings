// Sound: has one pool of workers for the archive and one for reading, with a channel between them.

package waitingorcomputing

import (
	"runtime"
	"sync"
)

// ReadAll returns the text of each photo.
func ReadAll(photos []string, allowed int, fetch func(photo string) []byte, read func(scan []byte) string) []string {
	type scan struct {
		i    int
		data []byte
	}
	next, scans := make(chan int), make(chan scan)

	var fetchers sync.WaitGroup
	for range allowed {
		fetchers.Go(func() {
			for i := range next {
				scans <- scan{i, fetch(photos[i])}
			}
		})
	}
	go func() {
		for i := range photos {
			next <- i
		}
		close(next)
		fetchers.Wait()
		close(scans)
	}()

	texts := make([]string, len(photos))
	var readers sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		readers.Go(func() {
			for s := range scans {
				texts[s.i] = read(s.data)
			}
		})
	}
	readers.Wait()
	return texts
}
