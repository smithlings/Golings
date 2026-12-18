// fallthrough, as the last statement of a case, runs the body of the
// next case too. It is rare in Go code, and it is unconditional: the next
// case's expression is not checked.
//
//	switch n {
//	case 1:
//		fmt.Println("one")
//		fallthrough
//	case 2:
//		fmt.Println("two")
//	}
//
// With n set to 1 this prints "one" and then "two". With n set to 2 it
// prints only "two". It fits when each case is "everything below, plus
// more".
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
		fallthrough
	case "editor":
		perms = append(perms, "write")
		fallthrough
	case "viewer":
		perms = append(perms, "read")
	}
	return perms
}
