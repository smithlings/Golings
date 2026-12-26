// Wrong: the auditor stands in the chain, so admins and editors see the log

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
	case "auditor":
		perms = append(perms, "log")
		fallthrough
	case "viewer":
		perms = append(perms, "read")
	}
	return perms
}
