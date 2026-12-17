// I AM NOT DONE

// Before you fix code, break it. An input you found yourself teaches you
// what the code gets wrong, and it stays behind as a test that keeps the
// bug from coming back. A test someone else wrote only tells you that one
// case. ParseCents turns a price typed into a form into cents. It passes
// every test in price_test.go, and it is still wrong.
//
// A row in a table is the cheapest breaking input:
//
//	{in: "3", want: 300},
//
// TODO:
//  1. breaking_test.go holds at least one row that the original
//     ParseCents (frozen in price_original.go) gets wrong.
//  2. ParseCents in price.go handles every row, yours and the hidden
//     ones in price_test.go.
package breakitfirst
