// I AM NOT DONE

// The go tool enforces directories named internal. A package under
// a/b/internal/ can be imported only by code whose import path is a/b or
// begins with a/b/. Anything else gets "use of internal package not allowed".
// The path decides, not the module.
//
// Nobody else can depend on code under internal/, so you can change it
// without breaking other teams.
//
//	example.com/shop/internal/pricing  importable by example.com/shop/...
//	                                   refused for example.com/anything-else
//
// A module is a directory with a go.mod file and the packages below it. The
// one to fix is in testdata/shop. Other teams import
// example.com/shop/pricing for its Format function, and the shop is happy to
// support that. But some of them have started to use the discount codes too,
// and the shop wants to change those every week.
//
// Ask yourself: Which part of pricing may other teams build on, and which part
// belongs to the shop alone?
//
// Done when:
//
//   - go run ./cmd/shop in testdata/shop still prints 36.00.
//   - Another module can still import example.com/shop/pricing, and finds only
//     Format there.
//   - The discount code is in a package under testdata/shop/internal/. Its name is
//     up to you. When a module such as example.com/other imports it, the build is refused with "use of
//     internal package not allowed".
//   - pricing is the only package that another module can import.
package internal
