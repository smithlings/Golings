package clone

import (
	"bytes"
	"testing"
)

func TestHeader(t *testing.T) {
	packet := []byte{0xCA, 0xFE, 0xBA, 0xBE, 1, 2, 3}
	h := Header(packet)
	if !bytes.Equal(h, []byte{0xCA, 0xFE, 0xBA, 0xBE}) {
		t.Fatalf("Header = % x, want ca fe ba be: copy into an empty slice copies 0 bytes", h)
	}
	h[0] = 0
	if packet[0] != 0xCA {
		t.Errorf("changing the header changed the packet: return a copy, not a window")
	}
}
