// Wrong: the auditor falls into the case of the admin and may delete and write

package permissions

func Permissions(role string) []string {
	var perms []string
	switch role {
	case "auditor":
		perms = append(perms, "log")
		fallthrough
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
