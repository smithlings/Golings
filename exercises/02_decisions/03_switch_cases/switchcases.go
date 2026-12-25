// I AM NOT DONE

// A Go switch runs the first matching case and stops. There is no
// implicit fallthrough, so you never write break at the end of a case.
//
// A case with no body does nothing. With n set to 1 here, only "one" is
// printed, and nothing runs into the second case:
//
//	switch n {
//	case 1:
//		fmt.Println("one")
//	case 2:
//		fmt.Println("two")
//	}
//
// One case can hold several values, separated by commas.
//
// TODO:
//  1. Run the exercise and work out which methods count as safe, and why.
//  2. Fix IsSafeMethod so it reports GET, HEAD, OPTIONS and TRACE as safe.
//
// Done when: IsSafeMethod returns true for exactly GET, HEAD, OPTIONS and
// TRACE (case-sensitive) and false for every other method.
package switchcases

// IsSafeMethod reports whether an HTTP method is defined as safe
// (read-only) by RFC 9110.
func IsSafeMethod(method string) bool {
	switch method {
	case "GET":
	case "HEAD":
	case "OPTIONS":
	case "TRACE":
		return true
	}
	return false
}
