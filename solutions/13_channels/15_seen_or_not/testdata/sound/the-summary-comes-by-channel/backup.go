// Sound: the goroutine keeps the numbers to itself and sends the finished line.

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

	problem string
	failed  atomic.Bool
	summary chan string // has room for the line, and every Summary puts it back
}

// Start begins to copy the files to the disk.
func Start(disk string, files []string, copyFile func(disk, file string) error, freeSpace func(disk string) int) *Backup {
	b := &Backup{disk: disk, summary: make(chan string, 1)}
	go b.run(files, copyFile, freeSpace)
	return b
}

func (b *Backup) run(files []string, copyFile func(disk, file string) error, freeSpace func(disk string) int) {
	copied := 0
	for _, file := range files {
		b.mu.Lock()
		b.current = file
		b.mu.Unlock()
		if err := copyFile(b.disk, file); err != nil {
			b.problem = file + ": " + err.Error()
			b.failed.Store(true)
			break
		}
		copied++
	}
	b.summary <- fmt.Sprintf("%d files copied, %d GB free", copied, freeSpace(b.disk))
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
	line := <-b.summary
	b.summary <- line
	return line
}
