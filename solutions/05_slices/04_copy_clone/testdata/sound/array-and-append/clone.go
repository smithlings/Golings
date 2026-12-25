// Sound: turns the four bytes into an array, which is a copy, and appends the lines to nothing.

package clone

func Header(packet []byte) []byte {
	h := [4]byte(packet)
	return h[:]
}

func LastLines(log []string, n int) []string {
	return append([]string(nil), log[max(0, len(log)-n):]...)
}
