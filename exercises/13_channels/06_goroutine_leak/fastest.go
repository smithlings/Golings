// I AM NOT DONE

// A goroutine blocked forever on a send is a leak. The garbage collector
// never frees it or anything it references. In a server, each request
// leaks a few more until the process runs out of memory.
//
// A send on an unbuffered channel blocks until someone receives. A send on
// a buffered channel blocks only when the buffer is full, so a buffer with
// room for every sender means no send blocks.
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
