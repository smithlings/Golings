// I AM NOT DONE

// fallthrough, as the last statement of a case, runs the body of the
// next case too. The next case's expression is not checked.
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
// prints only "two". It fits when a case is "the next one, plus more".
//
// A []string is a list of strings, and append adds to its end. A list that nothing was
// put into is nil.
//
// TODO: Each role gets only its first permission. Make Permissions return
// all of them, in this order:
//
//	admin      delete, write, read
//	editor     write, read
//	auditor    log, read
//	viewer     read
//
// An auditor checks what the others did, and must never be able to write.
// Only an auditor sees the log. You may move cases and use fallthrough
// where it helps.
//
// Done when: Permissions returns the lists above, and nil for any other role.
package permissions

func Permissions(role string) []string {
	var perms []string
	switch role {
	case "admin":
		perms = append(perms, "delete")
	case "editor":
		perms = append(perms, "write")
	case "auditor":
		perms = append(perms, "log")
	case "viewer":
		perms = append(perms, "read")
	}
	return perms
}
