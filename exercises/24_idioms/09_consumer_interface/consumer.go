// I AM NOT DONE

// In Go a type satisfies an interface without naming it, so the package
// that uses a value declares the interface, with only the methods it calls.
// The package that implements it returns a concrete type. "The bigger the
// interface, the weaker the abstraction."
//
//	type tokenSource interface{ Token(ctx context.Context) (string, error) }
//
// io.Reader is the standard library's best known case: one method, declared
// once, satisfied by files, buffers and network connections that never name
// it.
//
// testdata/shop is a module with two packages, store and billing.
//
// TODO:
//  1. Change shop so that store offers a concrete type, and billing (and its
//     tests) depend only on what billing calls. go run . must still print
//     1200.
package consumerinterface
