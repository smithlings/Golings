// A school copies its files to a second disk every night. A screen in the office shows which
// file is being copied. The program has worked every night for a year, and its test was
// always green. Nobody ever ran it with -race.
//
// "It has always worked" says what happened so far. Here the question is what is sure. One
// goroutine writes a variable, and another one reads it. Is the new value there? Only if
// something makes an order that leads from the write to the read:
//
//	price = 250     // one goroutine writes
//	mu.Unlock()     // and gives a signal,
//
//	mu.Lock()       // the other one gets the signal
//	print(price)    // and reads
//
// The READMEs of chapters 12 and 13 list what else can be such a signal. Without one, the
// reader may come too early, and Go does not even promise that it ever sees the new value.
//
// Some reads in this file are sure, and some were only lucky. Say in PREDICT.md which is which.
// Then repair the lucky ones. What is sure can stay as it is.
//
// Done when:
//
//   - Start(disk, files, copyFile, freeSpace) returns a *Backup at once. A goroutine calls
//     copyFile for one file after the other and stops at the first error. Then it asks
//     freeSpace, which can take long.
//   - Current returns the file that is being copied, and does not wait until it is copied.
//   - Problem returns the file and its error, such as "marks.txt: disk full", or "" as long
//     as there is none. It does not wait either.
//   - Summary waits until all is done, and returns "2 files copied, 40 GB free", always with
//     the final numbers.
//   - The office may call all three at any time and more than once, and go test -race reports
//     no race.
package seenornot

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Backup copies the files of one night.
type Backup struct {
	disk string

	mu      sync.Mutex // guards current
	current string

	copied  int
	free    int // in GB
	problem string
	failed  atomic.Bool
	done    chan struct{}
}

// Start begins to copy the files to the disk.
func Start(disk string, files []string, copyFile func(disk, file string) error, freeSpace func(disk string) int) *Backup {
	b := &Backup{disk: disk, done: make(chan struct{})}
	go b.run(files, copyFile, freeSpace)
	return b
}

func (b *Backup) run(files []string, copyFile func(disk, file string) error, freeSpace func(disk string) int) {
	for _, file := range files {
		b.mu.Lock()
		b.current = file
		b.mu.Unlock()
		if err := copyFile(b.disk, file); err != nil {
			b.problem = file + ": " + err.Error()
			b.failed.Store(true)
			break
		}
		b.copied++
	}
	b.free = freeSpace(b.disk)
	close(b.done) // last, because Summary sees only what was written before it
}

// Current returns the file that is being copied.
func (b *Backup) Current() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.current
}

// Problem returns what went wrong, or "".
func (b *Backup) Problem() string {
	if !b.failed.Load() {
		return ""
	}
	return b.problem
}

// Summary waits for the end and returns the line for the morning.
func (b *Backup) Summary() string {
	<-b.done
	return fmt.Sprintf("%d files copied, %d GB free", b.copied, b.free)
}
