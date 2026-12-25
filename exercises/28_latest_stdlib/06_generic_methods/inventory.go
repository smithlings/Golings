// I AM NOT DONE

// Since Go 1.27 a method can declare its own type parameters, in addition
// to the ones its receiver type already has.
//
//	func (s Stack[T]) Fold[A any](start A, f func(A, T) A) A { ... }
//
// Before 1.27 this had to be a top-level function that took the stack as
// its first argument, because a method could only use the receiver's
// parameters. A generic method cannot
// satisfy an interface method, and interfaces cannot declare generic
// methods, so generic methods are a convenience on concrete types.
//
// Done when: a List made with Of has a Pluck method, so the test's calls
// like skus.Pluck(...) compile and return the plucked values in order.
package inventory

type List[T any] struct {
	items []T
}

func Of[T any](items ...T) List[T] { return List[T]{items: items} }

func (l List[T]) Items() []T { return l.items }

// Pluck returns a new list holding f applied to each item.
func Pluck[T, U any](l List[T], f func(T) U) List[U] {
	out := make([]U, 0, len(l.items))
	for _, item := range l.items {
		out = append(out, f(item))
	}
	return List[U]{items: out}
}
