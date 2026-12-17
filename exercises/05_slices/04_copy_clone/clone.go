// I AM NOT DONE

// A sub-slice like packet[:4] is a window onto the same array. Writing
// through it changes the original. To hand out an independent copy, clone:
//
//	own := slices.Clone(s) // new array, same elements
//
// The older built-in copy(dst, src) copies min(len(dst), len(src))
// elements. Copying into a nil or empty dst copies nothing, and that is
// the bug in this exercise.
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
