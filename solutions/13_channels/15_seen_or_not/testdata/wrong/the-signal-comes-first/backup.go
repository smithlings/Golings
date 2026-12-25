// Wrong: failed is stored before problem is written, so whoever sees the signal may miss the text.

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
			b.failed.Store(true)
			b.problem = file + ": " + err.Error()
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
