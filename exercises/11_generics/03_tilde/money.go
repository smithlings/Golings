// I AM NOT DONE

// A constraint can be a union of types, such as int | float64. That union
// holds those two types and nothing else. A named type such as
// `type Cents int64` is a different type from int64, so it does not satisfy
// int64 | float64, even though int64 is its underlying type.
//
// Putting a tilde before a term widens it to "every type whose underlying
// type is this one". With the plain constraint string, a call such as
// Show(Level("warn")), where Level is declared as type Level string, does
// not compile.
//
// Run the exercise and read the compiler error.
//
// Done when: Sum adds up a []int as well as slices of the named types Cents
// and Celsius.
package money

type Number interface {
	int | int64 | float64
}

func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

type Cents int64

type Celsius float64
