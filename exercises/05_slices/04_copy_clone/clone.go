// I AM NOT DONE

// A sub-slice like packet[:4] is a window onto the same array. Writing
// through it changes the original. An independent copy needs an array of
// its own.
//
// The built-in copy(dst, src) copies min(len(dst), len(src)) elements:
//
//	dst := make([]int, 2)
//	n := copy(dst, []int{7, 8, 9}) // n is 2, dst is [7 8]
//
// Copying into a nil or empty dst copies nothing, and that is the bug in
// this exercise. The slices package also has a one-call way to copy.
//
// TODO:
//  1. Run the test: Header returns nothing.
//  2. Make Header return its own copy of the first four bytes.
//
// Done when: Header returns the first four bytes of the packet, and
// changing the result leaves the packet unchanged.
package clone

// Header returns a copy of the first four bytes of packet.
func Header(packet []byte) []byte {
	var out []byte
	copy(out, packet[:4])
	return out
}
