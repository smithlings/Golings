// I AM NOT DONE

// Functions are values: you can store them, pass them, and return them.
// A parameter of type func(Order) bool lets the caller decide what to
// keep, and a function that returns such a func builds predicates from
// settings:
//
//	func Longer(n int) func(string) bool {
//		return func(s string) bool { return len(s) > n }
//	}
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
	return orders
}

func MinTotal(min int) func(Order) bool {
	return nil
}

func Paid(o Order) bool {
	return true
}
