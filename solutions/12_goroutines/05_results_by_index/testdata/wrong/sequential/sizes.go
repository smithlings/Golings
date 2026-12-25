// Wrong: measures one file after another, so there is nothing left to race.

package resultsbyindex

// Sizes measures every file concurrently. sizes[i] is the size of files[i].
func Sizes(files []string, measure func(path string) int64) []int64 {
	sizes := make([]int64, len(files))
	for i, file := range files {
		sizes[i] = measure(file)
	}
	return sizes
}
