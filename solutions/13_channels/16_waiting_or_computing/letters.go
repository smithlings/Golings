// A museum has photos of old letters, and wants the text of each one. The program gets a photo
// from an archive in another city, and then reads the handwriting on it. The archive takes a
// second to answer. Reading a letter keeps a processor busy for a tenth of a second, and needs
// 200 MB of memory meanwhile.
//
// The museum says that it is too slow. A colleague says: "Then take more goroutines." You
// know from 13_channels/04 and 13_channels/07 how to let a certain number run at the same
// time. The question here is which number, and why. Fill in PREDICT.md first.
//
// Go tells you how much of the computer it may use:
//
//	runtime.GOMAXPROCS(0) // how many goroutines can run in the same moment, such as 4
//
// With 0 it only answers and changes nothing. The number can be smaller than the number of
// processors, for example in a container that gets a part of the computer, and it can change
// while the program runs.
//
// Done when:
//
//   - ReadAll(photos, allowed, fetch, read) returns the texts in the order of photos. The text
//     of a photo is read(fetch(photo)).
//   - The archive allows that many requests at the same time, and never gets more.
//   - Never are more letters being read at the same time than goroutines can run in the same
//     moment. ReadAll asks Go for that number at each call.
//   - 200 letters, with 50 requests allowed, take at most 10 seconds with 4 processors and at
//     most 15 seconds with 2. The tests use a clock that jumps, so you do not wait for it.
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
	wg.Wait()
	return texts
}
