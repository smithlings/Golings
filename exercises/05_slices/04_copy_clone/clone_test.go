package clone

import (
	"bytes"
	"fmt"
	"runtime"
	"slices"
	"testing"
)

func TestHeader(t *testing.T) {
	packet := []byte{0xCA, 0xFE, 0xBA, 0xBE, 1, 2, 3}
	h := Header(packet)
	if !bytes.Equal(h, []byte{0xCA, 0xFE, 0xBA, 0xBE}) {
		t.Fatalf("Header = % x, want ca fe ba be", h)
	}
	h[0] = 0
	if packet[0] != 0xCA {
		t.Errorf("changing the header changed the packet: the two share memory")
	}
	gif := []byte("GIF89a")
	if h := Header(gif); string(h) != "GIF8" || string(gif) != "GIF89a" {
		t.Errorf("Header(GIF89a) = %q, and the packet is %q now; want GIF8, and the packet as it was", h, gif)
	}
}

func TestLastLines(t *testing.T) {
	log := []string{"start", "load", "ready", "stop"}
	before := slices.Clone(log)
	for _, tt := range []struct {
		n    int
		want []string
	}{{2, []string{"ready", "stop"}}, {4, log}, {9, log}, {0, nil}} {
		if got := LastLines(log, tt.n); !slices.Equal(got, tt.want) {
			t.Errorf("LastLines(%q, %d) = %q, want %q", before, tt.n, got, tt.want)
		}
		if !slices.Equal(log, before) {
			t.Fatalf("LastLines(%q, %d) changed the log to %q", before, tt.n, log)
		}
		clear(LastLines(log, tt.n))
		if !slices.Equal(log, before) {
			t.Fatalf("the caller cleared the result of LastLines(%q, %d), and the log is %q now", before, tt.n, log)
		}
	}
}

// heapKB returns how much memory is in use after a garbage collection.
func heapKB() int {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int(m.HeapAlloc / 1024)
}

func TestLastLinesLetsTheLogGo(t *testing.T) {
	before := heapKB()
	log := make([]string, 100_000)
	for i := range log {
		log[i] = fmt.Sprintf("line %d", i)
	}
	last := LastLines(log, 3)
	log = nil // from here on, only last can keep the lines in memory
	if kept := heapKB() - before; kept > 500 {
		t.Errorf("somebody holds the last %d lines of a log, and %d KB stay in memory, want almost nothing", len(last), kept)
	}
	runtime.KeepAlive(last)
}
