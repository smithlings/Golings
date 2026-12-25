// Wrong: copies only when lines are left out, so a caller who asks for all lines holds the log itself.

package clone

func Header(packet []byte) []byte { return append([]byte(nil), packet[:4]...) }

func LastLines(log []string, n int) []string {
	if n >= len(log) {
		return log
	}
	return append([]string(nil), log[len(log)-n:]...)
}
