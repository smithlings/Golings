// http.ListenAndServe(addr, h) is fine for a demo. The server it builds has
// no timeouts, so slow clients can hold connections open forever, and you
// cannot stop it cleanly. In production, build an *http.Server yourself
// (see NewServer) and shut it down when asked:
//
//   - srv.Serve(ln) blocks until the server stops.
//   - srv.Shutdown(ctx) stops accepting connections, waits for requests in
//     flight to finish (or for ctx to expire), and makes Serve return
//     http.ErrServerClosed. That error means the server was told to stop,
//     so it is not a failure.
//
// Shutdown needs a context that is still alive, and the one that triggered
// the shutdown is already cancelled. context.WithoutCancel(ctx) keeps its
// values and drops the cancellation.
//
// TODO: rewrite Run. It should:
//  1. serve on ln in a goroutine and send Serve's error on a channel
//  2. call Shutdown with a 10 second timeout when ctx is done
//  3. return nil after a clean shutdown, or Serve's error if it failed
package serve

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// NewServer returns a server with timeouts suited to a JSON API.
func NewServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
}

// Run serves on ln until ctx is cancelled, then shuts down gracefully.
func Run(ctx context.Context, srv *http.Server, ln net.Listener) error {
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
