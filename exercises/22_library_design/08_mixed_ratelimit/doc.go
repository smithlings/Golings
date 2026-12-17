// I AM NOT DONE

// A library is tested hardest by callers who use it in ways its own tests
// never did. They leave it as a zero value inside their own struct, they
// call it from every request at once, and they branch on its errors with
// errors.Is instead of reading the messages. Each of those is a promise
// the package makes whether or not it meant to.
//
// This package is a small rate limiter with HTTP middleware. The team that
// adopted it reports that their API answers 500 to clients who send too
// many requests, and, once someone tried a quick fix, 429 to everyone.
// The reports and the tests point at middleware.go, because that is where
// the status codes are written. Ask where middleware.go gets its answers.
//
// Done when: a zero Limiter behind Middleware lets each client through
// DefaultRate times at once, then answers 429 with a Retry-After of 1, and
// lets the client through again once a token is back; the error Take returns
// when it refuses matches ErrLimited with errors.Is and names the key; and
// the package exports exactly what it exports now.

// Package ratelimit limits how often each client, such as an IP address or
// an API key, may make requests, and provides HTTP middleware that
// enforces the limit.
//
// Ask yourself: Where does middleware.go get the status codes it writes?
package ratelimit
