// I AM NOT DONE

// A slice has a length (elements you can read) and a capacity (room in the
// backing array before append must reallocate). make sets both:
//
//	flags := make([]bool, 3)    // len 3, cap 3: [false false false]
//	buf := make([]byte, 0, 64)  // len 0, cap 64: empty, room for 64
//
// When you know the final size, allocate once, and pick the form that
// matches how you fill the slice. make([]T, n) followed by append gives you
// n zeros and then your values.
//
// TODO:
//  1. Run the test and look at the extra zeros.
//  2. Fix the make call so Squares returns exactly n values and never
//     reallocates (its capacity is n).
//
// Done when: Squares(4) returns [1 4 9 16] with capacity 4.
package capacity

// Squares returns 1, 4, 9, ..., n*n.
func Squares(n int) []int {
	out := make([]int, n)
	for i := range n {
		out = append(out, (i+1)*(i+1))
	}
	return out
}
