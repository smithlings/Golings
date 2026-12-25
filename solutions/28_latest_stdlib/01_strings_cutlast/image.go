// strings.CutLast (Go 1.27, along with bytes.CutLast) works like
// strings.Cut from the other end. It splits around the last separator and
// gives the same three results:
//
//	before, after, found := strings.Cut("key=value=1", "=")
//	// "key", "value=1", true
//
// Before 1.27 this took strings.LastIndex and two slice expressions.
//
// A container image reference is a name, then an optional ":tag". The name
// can contain a registry port, which also uses a colon:
//
//	registry.example.com:5000/team/api:v1.2
//
// Real references can also end in a digest, "api@sha256:...". ParseImage
// does not handle those.
//
// Done when: ParseImage returns the name and tag of every reference in the
// test, including ones with a registry port, and the tag "latest" when the
// reference has none.
package cutlast

import "strings"

// ParseImage splits an image reference into its name and tag. The tag
// defaults to "latest". ref must not have a digest.
func ParseImage(ref string) (string, string) {
	name, tag, ok := strings.CutLast(ref, ":")
	if !ok || strings.Contains(tag, "/") {
		return ref, "latest"
	}
	return name, tag
}
