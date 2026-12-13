// I AM NOT DONE

// A constraint can be a union of types, such as int | float64. That union
// holds those two types and nothing else. A named type such as
// `type Cents int64` is a different type from int64, so it does not satisfy
// int64 | float64, even though int64 is its underlying type.
//
// A tilde widens the term to "every type whose underlying type is this":
//
//	type Text interface { ~string } // string, and any type Name string
//
// TODO:
//  1. Read the compiler error: Cents and Celsius do not satisfy Number.
//  2. Fix Number so named types built on its types are accepted too.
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
