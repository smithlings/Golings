// Wrong: the header and the packet share memory.

package clone

import "slices"

// Header returns a copy of the first four bytes of packet.
func Header(packet []byte) []byte {
	return packet[:4]
}

// LastLines returns the last n lines of a log.
func LastLines(log []string, n int) []string {
	return slices.Clone(log[max(0, len(log)-n):])
}
