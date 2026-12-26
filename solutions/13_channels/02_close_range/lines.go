// `for v := range ch` receives until the channel is closed. If nobody
// closes it, the loop waits forever. close(ch) says "no more values".
//
// A receive from a closed, empty channel does not wait. It gives the zero value at
// once. With v, ok := <-ch, ok is then false.
//
// The sender closes the channel. Only the sender knows when it is finished,
// and sending on a closed channel panics. If you return a receive-only
// channel (<-chan T), the compiler enforces this, because the caller can
// neither close it nor send on it.
//
// Done when: CountErrors returns, and reports how many lines of the log Lines
// sent contain an error.
package closerange

import "strings"

// Lines streams each line of a log, without its newline.
func Lines(log string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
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
