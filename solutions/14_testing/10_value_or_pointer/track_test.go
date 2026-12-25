package valueorpointer

import (
	"fmt"
	"strings"
	"testing"
)

// run is n lines that go 3 to the right and 4 up each time, which is a step of 5.
func run(n int) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("%d,%d.0", 3*i, 4*i)
	}
	return lines
}

func read(t *testing.T, lines []string) *Track {
	t.Helper()
	track, err := Read(lines)
	if err != nil {
		t.Fatal(err)
	}
	return track
}

func TestTrack(t *testing.T) {
	track := read(t, run(101))
	if track.Len() != 101 || track.Length() != 500 {
		t.Errorf("101 lines, 5 metres apart: Len() = %d, Length() = %v; want 101 and 500", track.Len(), track.Length())
	}
	track.Add(Point{X: 300, Y: 412})
	track.Add(Point{X: 300, Y: 400})
	if track.Len() != 103 || track.Length() != 524 {
		t.Errorf("after two calls of Add with 12 metres each: Len() = %d, Length() = %v; want 103 and 524", track.Len(), track.Length())
	}
	if empty := read(t, nil); empty.Len() != 0 || empty.Length() != 0 {
		t.Errorf("no lines: Len() = %d, Length() = %v; want 0 and 0", empty.Len(), empty.Length())
	}
}

func TestBadLine(t *testing.T) {
	for _, bad := range []string{"", "12.5", "a,1", "1,b"} {
		_, err := Read([]string{"0,0", "1,1", bad, "2,2"})
		if err == nil || !strings.Contains(err.Error(), "3") {
			t.Errorf("line 3 is %q: the error is %v, want one that names line 3", bad, err)
		}
	}
}

func TestAllocations(t *testing.T) {
	count := func(n int) (reading, length float64) {
		lines := run(n)
		reading = testing.AllocsPerRun(5, func() { read(t, lines) })
		track := read(t, lines)
		length = testing.AllocsPerRun(5, func() { track.Length() })
		return reading, length
	}
	short, l1 := count(100)
	long, l2 := count(10_000)
	t.Logf("Read: %v allocations for 100 lines, %v for 10,000. Length: %v and %v", short, long, l1, l2)
	if long > short+30 {
		t.Errorf("Read makes %v allocations for 100 lines and %v for 10,000; want about the same number", short, long)
	}
	if l1 > 0 || l2 > 0 {
		t.Errorf("Length makes %v allocations for 100 points and %v for 10,000; want none", l1, l2)
	}
}
