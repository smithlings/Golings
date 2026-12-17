// I AM NOT DONE

// The go tool enforces directories named internal. A package under
// a/b/internal/ can be imported only by code rooted at a/b/. Anything else,
// including another module, gets "use of internal package not allowed".
//
// Nobody outside can depend on code under internal/, so you can change it
// without breaking anyone.
//
//	example.com/shop/internal/pricing  importable by example.com/shop/...
//	                                   refused for example.com/anything-else
//
// The module to fix is in testdata/shop. Other teams have started
// importing example.com/shop/pricing, and the discount codes inside are
// not something the shop wants to support.
//
// Ask yourself: Who may import pricing, and who is outside the boundary?
//
// Done when: testdata/shop has no pricing/ at its root, go run ./cmd/shop
// still prints 3600, and a build in another module that imports
// example.com/shop/internal/pricing is refused with "use of internal package
// not allowed".
package internal
