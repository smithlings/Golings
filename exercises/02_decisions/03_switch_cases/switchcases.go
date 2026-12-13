// I AM NOT DONE

// A Go switch runs the first matching case and stops. There is no
// implicit fallthrough, so you never write break at the end of a case.
// The flip side surprises people coming from C or Java: an empty case
// does not share the next case's body. It matches, does nothing, and
// leaves the switch.
//
// To match several values, list them in one case:
//
//	switch ext {
//	case ".jpg", ".jpeg", ".png":
//		return "image"
//	}
//
// TODO:
//  1. Run the exercise: GET is reported as unsafe. Work out why.
//  2. Fix IsSafeMethod by listing values in a case instead of relying on
//     empty cases. Safe methods are GET, HEAD, OPTIONS and TRACE.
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
