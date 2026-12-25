// Wrong: computes everything in the calling goroutine and ignores workers.

package workerpool

// Checksums computes sum(path) for every path.
func Checksums(paths []string, workers int, sum func(path string) uint32) map[string]uint32 {
	sums := make(map[string]uint32, len(paths))
	for _, path := range paths {
		sums[path] = sum(path)
	}
	return sums
}
