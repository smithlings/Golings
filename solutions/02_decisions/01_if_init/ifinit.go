// An if statement can start with a short statement, separated by a
// semicolon. Variables declared there exist only inside the if and its
// else branches, which keeps short-lived values like err out of the
// rest of the function:
//
//	if n := len(name); n == 0 {
//		return "no name"
//	} else if n > 20 {
//		return "too long"
//	} else {
//		return "fine"
//	}
//	// n does not exist here
//
// else stands on the same line as the closing brace before it.
//
// && means "and": if age > 17 && member { ... } runs only when both are true. You know ||,
// which means "or", from 01_basics/06.
//
// TODO:
//  1. Run the exercise: the compiler says n is undefined. Read why.
//  2. Rewrite PortOrDefault so it still declares n and err in the if
//     statement, and returns n only when it parsed and is a port number
//     from 1 to 65535. Anything else returns DefaultPort.
//
// Done when: PortOrDefault returns the parsed number when it is a port from
// 1 to 65535, and DefaultPort for anything else, including text that is not
// a number.
package ifinit

import "strconv"

const DefaultPort = 8080

func PortOrDefault(raw string) int {
	if n, err := strconv.Atoi(raw); err == nil && n >= 1 && n <= 65535 {
		return n
	}
	return DefaultPort
}
