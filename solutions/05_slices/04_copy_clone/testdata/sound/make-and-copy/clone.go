// Sound: makes a slice of the right length and copies into it, as before slices.Clone.

package clone

// Header returns a copy of the first four bytes of packet.
func Header(packet []byte) []byte {
	header := make([]byte, 4)
	copy(header, packet)
	return header
}

// LastLines returns the last n lines of a log.
func LastLines(log []string, n int) []string {
	last := log[max(0, len(log)-n):]
	return append(make([]string, 0, len(last)), last...)
}
