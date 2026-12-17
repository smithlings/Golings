// I AM NOT DONE

// `for v := range ch` receives until the channel is closed. If nobody
// closes it, the loop waits forever. close(ch) says "no more values".
//
// The sender closes the channel. Only the sender knows when it is finished,
// and sending on a closed channel panics. If you return a receive-only
// channel (<-chan T), the compiler enforces this, because the caller can
// neither close it nor send on it.
//
//	func Ticks(n int) <-chan int {
//		out := make(chan int)
//		go func() {
//			defer close(out) // runs when the goroutine is done sending
//			for i := range n {
//				out <- i
//			}
//		}()
//		return out
//	}
//
// TODO:
//  1. Run the exercise: CountErrors never finishes.
//  2. Fix Lines (the sender) so the range in CountErrors ends.
//
// Ask yourself: Why should the sender, not the receiver, close the channel?
package closerange

import "strings"

// Lines streams each line of a log, without its newline.
func Lines(log string) <-chan string {
	out := make(chan string)
	go func() {
		for line := range strings.Lines(log) {
			out <- strings.TrimSuffix(line, "\n")
		}
	}()
	return out
}

// CountErrors counts the lines that start with "ERROR".
func CountErrors(log string) int {
	n := 0
	for line := range Lines(log) {
		if strings.HasPrefix(line, "ERROR") {
			n++
		}
	}
	return n
}
