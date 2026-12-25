// Wrong: enough for a test with 10,000 numbers, and too little for the next one.

package capacity

// Squares returns 1, 4, 9, ..., n*n.
func Squares(n int) []int {
	out := make([]int, 0, n)
	for i := range n {
		out = append(out, (i+1)*(i+1))
	}
	return out
}

// Positive returns the numbers in nums that are above zero.
func Positive(nums []int) []int {
	out := make([]int, 0, 10_000)
	for _, n := range nums {
		if n > 0 {
			out = append(out, n)
		}
	}
	return out
}
