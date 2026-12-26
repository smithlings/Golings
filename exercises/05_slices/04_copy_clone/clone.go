// I AM NOT DONE

// A sub-slice like packet[:4] is a window onto the same array. Writing
// through it changes the original. An independent copy needs an array of
// its own.
//
//	packet[2:4]           // elements 2 and 3
//	packet[2:]            // all from element 2 on
//	packet[2:4:4]         // elements 2 and 3, with a capacity that ends at 4 as well
//	packet[len(packet)-1] // the last element. packet[-1] does not compile
//
// The built-in copy(dst, src) copies min(len(dst), len(src)) elements:
//
//	dst := make([]int, 2)
//	n := copy(dst, []int{7, 8, 9}) // n is 2, dst is [7 8]
//
// The garbage collector frees an array when nothing points into it any more.
//
// A server reads packets into one buffer, and keeps the last lines of each log for its
// status page. Fill in PREDICT.md first.
//
// TODO:
//  1. Make Header return its own copy of the first four bytes.
//  2. LastLines gives the right lines. Find out what it costs, and repair that.
//
// Done when:
//
//   - Header returns the first four bytes of the packet, and changing the result
//     leaves the packet unchanged.
//   - LastLines returns the last n lines, or all of them when there are fewer. The log stays
//     as it is, also when the caller changes the result.
//   - The other lines can be freed while somebody still holds the result.
package clone

// Header returns a copy of the first four bytes of packet.
func Header(packet []byte) []byte {
	var out []byte
	copy(out, packet[:4])
	return out
}

// LastLines returns the last n lines of a log.
func LastLines(log []string, n int) []string {
	return log[max(0, len(log)-n):]
}
