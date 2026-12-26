// Functions are values: you can store them, pass them, and return them.
// A parameter of type func(Order) bool lets the caller decide what to
// keep. A function that answers yes or no like this is called a predicate. A
// function can also return a func, built from settings:
//
//	func Prefixer(p string) func(string) string {
//		return func(s string) string { return p + s }
//	}
//	label := Prefixer("id-")
//	label("7") // "id-7"
//
// (The generics chapter makes Filter work for any element type, and the
// slices package has DeleteFunc and friends. Here the type is fixed.)
//
// TODO:
//  1. Implement Filter: return the orders for which keep returns true,
//     in their original order.
//  2. Implement MinTotal: a predicate that keeps orders whose Cents is at
//     least min.
//  3. Implement Paid: a plain function usable as a predicate directly,
//     Filter(orders, Paid).
//
// Done when: Filter with Paid, with MinTotal(10000), or with both
// combined keeps exactly the matching Order values, in their original
// order.
package orders

type Order struct {
	ID    string
	Cents int
	Paid  bool
}

func Filter(orders []Order, keep func(Order) bool) []Order {
	var kept []Order
	for _, o := range orders {
		if keep(o) {
			kept = append(kept, o)
		}
	}
	return kept
}

func MinTotal(min int) func(Order) bool {
	return func(o Order) bool { return o.Cents >= min }
}

func Paid(o Order) bool {
	return o.Paid
}
