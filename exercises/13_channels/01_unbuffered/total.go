// I AM NOT DONE

// A channel passes values between goroutines. On an unbuffered channel a
// send blocks until another goroutine receives it, so the value changes
// hands and both goroutines continue. The receive also synchronises them,
// so you need no WaitGroup to wait for a single result.
//
//	errs := make(chan error)
//	go func() { errs <- upload(photo) }() // send
//	if err := <-errs; err != nil {        // receive, waits for the send
//		log.Print(err)
//	}
//
// Ask yourself: What would the sender do if no goroutine ever received?
//
// Done when: Total returns the sum of the invoice lines in cents, and 0 for no
// lines.
package unbuffered

// Total adds up the invoice lines in the background.
func Total(lines []int) int {
	sums := make(chan int)
	go func() {
		sum := 0
		for _, cents := range lines {
			sum += cents
		}
		sums <- sum
	}()
	return 0
}
