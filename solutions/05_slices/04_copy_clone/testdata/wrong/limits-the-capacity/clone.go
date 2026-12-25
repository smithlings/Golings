// Wrong: a smaller capacity protects the other lines, but the array is still the same.

package clone

import "slices"

// Header returns a copy of the first four bytes of packet.
func Header(packet []byte) []byte {
	return slices.Clone(packet[:4])
}

// LastLines returns the last n lines of a log.
func LastLines(log []string, n int) []string {
	return slices.Clip(log[max(0, len(log)-n):])
}
