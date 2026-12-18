// I AM NOT DONE

// A goroutine blocked forever on a send is a leak. The garbage collector
// never frees it or anything it references. In a server, each request
// leaks a few more until the process runs out of memory.
//
// A send blocks until the channel can take the value: for an unbuffered
// channel that means a receiver is waiting (01_unbuffered and
// 04_semaphore in this chapter cover both kinds).
//
// Ask yourself: Which goroutine is still running after Fastest returns, and
// what is it waiting for?
//
// Done when: Fastest returns the quickest mirror's reply, and no goroutine it
// started is still blocked after it returns.
package goroutineleak

// Fastest asks every mirror for the file and returns the first reply.
func Fastest(mirrors []string, fetch func(mirror string) string) string {
	replies := make(chan string)
	for _, mirror := range mirrors {
		go func() { replies <- fetch(mirror) }()
	}
	return <-replies
}
