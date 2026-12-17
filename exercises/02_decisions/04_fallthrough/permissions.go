// I AM NOT DONE

// fallthrough, as the last statement of a case, runs the body of the
// next case too. It is rare in Go code, and it is unconditional: the next
// case's expression is not checked.
//
//	switch plan {
//	case "pro":
//		limits = append(limits, "priority support")
//		fallthrough
//	case "basic":
//		limits = append(limits, "email support")
//	}
//
// It fits when each case is "everything below, plus more".
//
// TODO:
//  1. Make Permissions cumulative. An admin gets
//     delete, write and read, in that order. An editor gets write and
//     read. A viewer gets read.
//  2. An unknown role gets no permissions (nil).
//
// Done when: Permissions returns delete, write, read for "admin"; write,
// read for "editor"; read for "viewer"; and nil for any other role.
package permissions

func Permissions(role string) []string {
	var perms []string
	switch role {
	case "admin":
		perms = append(perms, "delete")
	case "editor":
		perms = append(perms, "write")
	case "viewer":
		perms = append(perms, "read")
	}
	return perms
}
