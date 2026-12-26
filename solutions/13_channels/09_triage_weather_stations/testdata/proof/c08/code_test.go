package c08

import (
	"os"
	"testing"
)

func openFiles(t *testing.T) int {
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Skip("this proof counts open files in /proc")
	}
	return len(entries)
}

func TestEveryReadingLeavesAFileOpen(t *testing.T) {
	before := openFiles(t)
	readings, done := make(chan Reading), make(chan error)
	dir := t.TempDir()
	go func() { done <- Archive(dir, readings) }()
	for i := range 101 {
		readings <- Reading{Station: "Alp", Unix: int64(i), Celsius: 4.5}
	}
	// 100 turns are complete, and the last one may be at any line.
	if got := openFiles(t) - before; got < 100 {
		t.Errorf("%d files open after 100 readings", got)
	}
	close(readings)
	if err := <-done; err != nil {
		t.Error(err)
	}
	if got := openFiles(t) - before; got != 0 {
		t.Errorf("%d files open after Archive returned", got)
	}
}
