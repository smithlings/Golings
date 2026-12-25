// Wrong: always the same header.

package clone

func Header([]byte) []byte { return []byte{0xCA, 0xFE, 0xBA, 0xBE} }

func LastLines(log []string, n int) []string {
	return append([]string(nil), log[max(0, len(log)-n):]...)
}
