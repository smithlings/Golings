// I AM NOT DONE

// Middleware is a function that takes a handler and returns a handler that
// does extra work around it, such as logging or authentication. Because it
// returns an http.Handler, middleware stacks: logging(auth(mux)).
//
//	func Logging(next http.Handler) http.Handler {
//		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//			start := time.Now()
//			next.ServeHTTP(w, r)
//			slog.Info("request", "path", r.URL.Path, "took", time.Since(start))
//		})
//	}
//
// To pass a value to the handlers further in, put it in the request's
// context. r.WithContext(ctx) does not change r. It returns a new request,
// and that is the one to pass on.
//
// Ask yourself: In what order do the middleware run around the handler?
//
// Done when: RequestID sets an X-Request-ID response header (the caller's,
// or a new one) and IDFrom in the next handler returns that same ID.
package requestid

import (
	"context"
	"crypto/rand"
	"net/http"
)

// ctxKey is unexported so no other package can collide with it.
type ctxKey struct{}

// RequestID tags every request with an ID, reusing the caller's
// X-Request-ID when there is one, and echoes it in the response.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = rand.Text()
		}
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), ctxKey{}, id)
		r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

// IDFrom returns the request ID stored in ctx, or "".
func IDFrom(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}
