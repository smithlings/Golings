// I AM NOT DONE

// A final parameter written ...T accepts any number of T values, and the
// function sees them as a []T. Zero arguments gives a nil slice.
//
//	func Log(level string, parts ...string) { ... }
//	Log("info")                 // parts is nil
//	Log("info", "a", "b")       // parts is []string{"a", "b"}
//
// To pass a slice you already have, put ... after it in the call. The
// built-in append works this way when you add one slice to another:
//
//	all = append(all, more...)
//
// A slice is not converted automatically: without the dots it counts as one
// single argument of the wrong type.
//
// TODO:
//  1. Run the exercise and read the compile error.
//  2. Fix InvoiceTotal so it adds up its line items.
//
// Done when: Total() is 0, Total(250, 1999, 1) is 2250, and
// InvoiceTotal([]int{1200, 300, 45}) is 1545.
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
