// I AM NOT DONE

// Mixed: slices, sorting, strings and errors.
//
// A job queue sends IDs to an API in batches. Each batch is one request
// line like "4,8,15". Batches must:
//
//   - sort the IDs and drop duplicates
//   - split them into groups of at most size
//   - render each group as comma-separated numbers
//   - return an error when size is less than 1
//   - leave the caller's slice alone
//
// slices.Compact removes adjacent repeats. slices.Chunk (which panics on
// a size below 1) returns an iterator of sub-slices:
//
//	for group := range slices.Chunk([]int{1, 2, 3}, 2) { ... } // [1 2], [3]
//
// TODO: implement Batches.
//
// Done when: Batches([15 4 8 4 42 16 23 8], 3) returns "4,8,15",
// "16,23,42" without reordering its input, Batches([3 1 2], 2) returns
// "1,2", "3", and size 0 returns an error.
package batches

func Batches(ids []int, size int) ([]string, error) {
	return nil, nil
}
