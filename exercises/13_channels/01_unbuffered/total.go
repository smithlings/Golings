// I AM NOT DONE

// A channel passes values between goroutines. On an unbuffered channel a
// send blocks until another goroutine receives it, so the value changes
// hands and both goroutines continue. The receive also synchronises them,
// so you need no WaitGroup to wait for a single result.
//
//	done := make(chan string)
//	go func() { done <- render(page) }() // send
//	html := <-done                       // receive, waits for the send
//
// TODO:
//  1. Total starts a goroutine that sums the invoice and sends the sum, but
//     never receives it. Receive from the channel and return the value.
//
// Ask yourself: What would the sender do if no goroutine ever received?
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
