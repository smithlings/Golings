// Wrong: every access has the lock and the race detector is quiet, but Summary can still come before free.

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
		b.mu.Lock()
		b.copied++
		b.mu.Unlock()
	}
	close(b.done)
	free := freeSpace(b.disk)
	b.mu.Lock()
	b.free = free
	b.mu.Unlock()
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
	b.mu.Lock()
	defer b.mu.Unlock()
	return fmt.Sprintf("%d files copied, %d GB free", b.copied, b.free)
}
