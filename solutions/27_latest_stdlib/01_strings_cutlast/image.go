// strings.CutLast (Go 1.27, along with bytes.CutLast) works like
// strings.Cut from the other end. It splits around the last separator:
//
//	before, after, found := strings.CutLast("2026-12-01.backup.tar.gz", ".")
//	// "2026-12-01.backup.tar", "gz", true
//
// Before 1.27 this took strings.LastIndex and two slice expressions.
//
// A container image reference is a name, then an optional ":tag". The name
// can contain a registry port, which also uses a colon:
//
//	registry.example.com:5000/team/api:v1.2
//
// TODO:
//  1. Split on the last colon, not the first.
//  2. When a "/" comes after the last colon, that colon belongs to a
//     registry port. Use the whole reference as the name and the tag
//     "latest".
package cutlast

import "strings"

// ParseImage splits an image reference into its name and tag. The tag
// defaults to "latest".
func ParseImage(ref string) (string, string) {
	name, tag, ok := strings.CutLast(ref, ":")
	if !ok || strings.Contains(tag, "/") {
		return ref, "latest"
	}
	return name, tag
}
