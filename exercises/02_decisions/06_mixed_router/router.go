// I AM NOT DONE

// Mixed: if with init, short-circuit, switch with several values, plus
// strings and strconv from chapter 01.
//
//	rest, ok := strings.CutPrefix("v1.2", "v") // "1.2", true
//	n, err := strconv.ParseUint("12", 10, 64)  // like Atoi, for digits only
//
// Status picks the HTTP status code a tiny API would answer with.
//
// TODO: implement Status so that
//   - any method other than GET, HEAD or POST gives 405
//   - "/health" gives 200
//   - "/users/<id>" gives 200 when id is a number from 1 to 100,
//     written in digits only, and 404 otherwise
//   - every other path gives 404
//
// Done when: Status returns 200, 404 or 405 for each method and path as
// listed above.
package router

func Status(method, path string) int {
	return 0
}
