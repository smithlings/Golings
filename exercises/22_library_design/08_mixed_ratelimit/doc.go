// I AM NOT DONE

// A library is tested hardest by callers who use it in ways its own tests
// never did. They leave it as a zero value inside their own struct, they
// call it from every request at once, and they branch on its errors with
// errors.Is instead of reading the messages.
//
// This package is a small rate limiter with HTTP middleware. The team that
// adopted it reports that their API answers 500 to clients who send too
// many requests, and, once someone tried a quick fix, 429 to everyone.
// The reports and the tests point at middleware.go, because that is where
// the status codes are written.
//
// Ask yourself: Where does middleware.go get the status codes it writes?
//
// Done when:
//
//   - A zero Limiter behind Middleware lets each client through DefaultRate
//     times at once.
//   - After that it answers 429 with a Retry-After of 1, and lets the client
//     through again once a token is back.
//   - When Take refuses, its error matches ErrLimited with errors.Is and names
//     the key.
//   - The package exports exactly what it exports now.

// Package ratelimit limits how often each client, such as an IP address or
// an API key, may make requests, and provides HTTP middleware that
// enforces the limit.
package ratelimit
