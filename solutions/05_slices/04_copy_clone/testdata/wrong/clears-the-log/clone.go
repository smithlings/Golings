// Wrong: frees the other lines by clearing the log of the caller.

package clone

func Header(packet []byte) []byte { return append([]byte(nil), packet[:4]...) }

func LastLines(log []string, n int) []string {
	first := max(0, len(log)-n)
	out := append([]string(nil), log[first:]...)
	clear(log[:first])
	return out
}
