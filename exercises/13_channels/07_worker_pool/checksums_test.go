package workerpool

import (
	"hash/crc32"
	"maps"
	"testing"
	"testing/synctest"
	"time"
)

func TestChecksums(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		paths := []string{"go.mod", "go.sum", "main.go", "README.md", "LICENSE"}
		want := map[string]uint32{}
		for _, p := range paths {
			want[p] = crc32.ChecksumIEEE([]byte(p))
		}
		got := Checksums(paths, 2, func(path string) uint32 {
			time.Sleep(10 * time.Millisecond)
			return crc32.ChecksumIEEE([]byte(path))
		})
		if !maps.Equal(got, want) {
			t.Errorf("Checksums = %v, want %v", got, want)
		}
	})
}

func TestChecksumsUsesItsWorkers(t *testing.T) {
	paths := []string{"a", "b", "c", "d", "e", "f"}
	for workers, want := range map[int]time.Duration{
		1: 60 * time.Millisecond, 2: 30 * time.Millisecond, 3: 20 * time.Millisecond,
	} {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			Checksums(paths, workers, func(string) uint32 { time.Sleep(10 * time.Millisecond); return 1 })
			if took := time.Since(start); took != want {
				t.Errorf("6 jobs of 10ms on %d workers took %v, want %v", workers, took, want)
			}
		})
	}
}
