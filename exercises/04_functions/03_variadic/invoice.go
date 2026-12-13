// I AM NOT DONE

// A final parameter written ...T accepts any number of T values, and the
// function sees them as a []T. Zero arguments gives a nil slice.
//
//	func Log(level string, parts ...string) { ... }
//	Log("info")                 // parts is nil
//	Log("info", "a", "b")       // parts is []string{"a", "b"}
//
// To pass a slice you already have, spread it with ...:
//
//	Log("info", fields...)
//
// A slice is not converted automatically: Log("info", fields) does not
// compile.
//
// TODO:
//  1. Run the exercise and read the compile error.
//  2. Fix InvoiceTotal so it passes its slice to Total.
package invoice

// Total adds amounts in cents.
func Total(cents ...int) int {
	sum := 0
	for _, c := range cents {
		sum += c
	}
	return sum
}

// InvoiceTotal adds the line items of an invoice.
func InvoiceTotal(lineItems []int) int {
	return Total(lineItems)
}
