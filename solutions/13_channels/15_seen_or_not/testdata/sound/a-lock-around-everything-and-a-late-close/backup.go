// Sound: one mutex guards all fields, and done closes at the very end.

package seenornot

import (
	"fmt"
	"sync"
)

// Backup copies the files of one night.
type Backup struct {
	disk string

	mu      sync.Mutex // guards all fields below
	current string

	copied  int
	free    int // in GB
	problem string
	done    chan struct{}
}

// Start begins to copy the files to the disk.
func Start(disk string, files []string, copyFile func(disk, file string) error, freeSpace func(disk string) int) *Backup {
	b := &Backup{disk: disk, done: make(chan struct{})}
	go b.run(files, copyFile, freeSpace)
	return b
}

func (b *Backup) run(files []string, copyFile func(disk, file string) error, freeSpace func(disk string) int) {
	defer close(b.done)
	defer func() {
		free := freeSpace(b.disk)
		b.mu.Lock()
		b.free = free
		b.mu.Unlock()
	}()
	for _, file := range files {
		b.mu.Lock()
		b.current = file
		b.mu.Unlock()
		if err := copyFile(b.disk, file); err != nil {
			b.mu.Lock()
			b.problem = file + ": " + err.Error()
			b.mu.Unlock()
			break
		}
		b.mu.Lock()
		b.copied++
		b.mu.Unlock()
	}
}

// Current returns the file that is being copied.
func (b *Backup) Current() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.current
}

// Problem returns what went wrong, or "".
func (b *Backup) Problem() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.problem
}

// Summary waits for the end and returns the line for the morning.
func (b *Backup) Summary() string {
	<-b.done
	b.mu.Lock()
	defer b.mu.Unlock()
	return fmt.Sprintf("%d files copied, %d GB free", b.copied, b.free)
}
