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
// A price is an optional minus sign, digits, and optionally a dot followed by
// one or two digits. "12.5" means 12.50, and the sign applies to the whole
// price. Spaces around the price are ignored. Anything else is an error, and
// so is a price too big for an int.
//
// The rows in hidden_test.go stay out of the way until one of your own rows
// breaks the original. They give the answers away, so open that file last.
//
// Done when:
//
//   - breaking_test.go holds at least one row.
//   - The original ParseCents, frozen in price_original.go, gets every row in
//     it wrong.
//   - ParseCents in price.go gets all rows right, yours and the hidden ones.
package breakitfirst
