// A slice has a length (elements you can read) and a capacity (room in the
// backing array before append must reallocate). make sets both:
//
//	flags := make([]bool, 3)    // len 3, cap 3: [false false false]
//	buf := make([]byte, 0, 64)  // len 0, cap 64: empty, room for 64
//
// When append finds no room, it allocates a bigger array and copies every
// element into it. A slice that starts without capacity goes through that
// again and again while it grows.
//
// TODO:
//  1. Run the test and look at the extra zeros.
//  2. Fix the make call in Squares.
//  3. Positive does not know how many values it will keep. Decide what it
//     does know, and choose the capacity from that.
//
// Done when:
//
//   - Squares(4) returns [1 4 9 16] with capacity 4.
//   - Positive returns the numbers above zero, in their order, and nothing else.
//     nums stays as it was.
//   - Positive allocates at most once, however long nums is, and does not take
//     far more room than nums needs.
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
	out := make([]int, 0, len(nums)) // never more than all of them
	for _, n := range nums {
		if n > 0 {
			out = append(out, n)
		}
	}
	return out
}
