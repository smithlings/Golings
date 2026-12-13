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
