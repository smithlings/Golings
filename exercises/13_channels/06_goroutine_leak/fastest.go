// I AM NOT DONE

// A goroutine blocked forever on a send is a leak. The garbage collector
// never frees it or anything it references. In a server, each request
// leaks a few more until the process runs out of memory.
//
// A common case is "first answer wins". You start N goroutines, take the
// first result and return, and the other N-1 try to send on an unbuffered
// channel that nobody will read again.
//
// The smallest fix is a buffer with room for every sender, so no send
// blocks:
//
//	results := make(chan T, len(workers))
//
// TODO:
//  1. Run the exercise: the test reports goroutines still blocked at the
//     end.
//  2. Fix Fastest so the losing goroutines can finish.
package goroutineleak

// Fastest asks every mirror for the file and returns the first reply.
func Fastest(mirrors []string, fetch func(mirror string) string) string {
	replies := make(chan string)
	for _, mirror := range mirrors {
		go func() { replies <- fetch(mirror) }()
	}
	return <-replies
}
