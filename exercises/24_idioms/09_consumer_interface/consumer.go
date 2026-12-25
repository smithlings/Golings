// I AM NOT DONE

// In Go a type satisfies an interface without naming it, so the package
// that uses a value declares the interface, with only the methods it calls.
// The package that implements it returns a concrete type. Rob Pike:
// "The bigger the interface, the weaker the abstraction."
//
//	type tokenSource interface{ Token(ctx context.Context) (string, error) }
//
// io.Reader is the standard library's best known case: one method, declared
// once, satisfied by files, buffers and network connections that never name
// it.
//
// testdata/shop is a module with two packages, store and billing.
//
// Done when:
//
//   - The shop module builds, passes its tests and prints 1200 from go run .
//   - store exports no interface, and NewStore returns a concrete type.
//   - store ships no mock for other packages' tests.
//   - billing declares an interface with only the methods billing calls.
//   - The fakes in billing_test.go carry no other methods.
package consumerinterface
