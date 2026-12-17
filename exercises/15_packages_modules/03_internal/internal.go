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
// TODO:
//  1. Move testdata/shop/pricing/ to testdata/shop/internal/pricing/.
//  2. Fix the import in testdata/shop/cmd/shop/main.go.
//
// Ask yourself: Who may import pricing, and who is outside the boundary?
package internal
