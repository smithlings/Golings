package resultsbyindex

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestSizesKeepsOrder(t *testing.T) {
	files := []string{"video.mp4", "notes.txt", "photo.jpg", "backup.tar"}
	known := map[string]int64{"video.mp4": 7_000_000, "notes.txt": 812, "photo.jpg": 240_000, "backup.tar": 90_000_000}
	delay := map[string]time.Duration{"video.mp4": 30, "notes.txt": 0, "photo.jpg": 20, "backup.tar": 10}

	got := Sizes(files, func(path string) int64 {
		time.Sleep(delay[path] * time.Millisecond) // the slow ones finish last
		return known[path]
	})
	want := []int64{7_000_000, 812, 240_000, 90_000_000}
	if !slices.Equal(got, want) {
		t.Errorf("Sizes() = %v, want %v: sizes[i] must belong to files[i]", got, want)
	}
}

func TestSizesIsConcurrent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		Sizes(make([]string, 5), func(string) int64 { time.Sleep(time.Second); return 1 })
		if took := time.Since(start); took >= 5*time.Second {
			t.Errorf("five files that each take 1s to measure took %v, want less: that is one file after another", took)
		}
	})
}
