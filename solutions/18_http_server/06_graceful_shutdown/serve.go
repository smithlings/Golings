// http.ListenAndServe(addr, h) is fine for a demo. The server it builds has
// no timeouts, so slow clients can hold connections open forever, and you
// cannot stop it cleanly. In production, build an *http.Server yourself
// (see NewServer) and shut it down when asked:
//
//   - srv.Serve(ln) blocks until the server stops.
//   - The server has a method that stops it gracefully: it stops accepting
//     connections, waits for requests in flight to finish (or for a context
//     to expire), and makes Serve return http.ErrServerClosed. That error
//     means the server was told to stop, so it is not a failure.
//
// That method needs a context that is still alive, and the one that
// triggered the shutdown is already cancelled.
//
// Ask yourself: Why can't the shutdown use the context that triggered it?
//
// Done when: Run serves on ln until ctx is done, then lets requests in flight
// finish (waiting up to 10 seconds) and returns nil after a clean shutdown,
// or Serve's error if serving failed. NewServer stays as it is.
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
