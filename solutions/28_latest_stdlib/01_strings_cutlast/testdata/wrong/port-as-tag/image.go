// Wrong: cuts at the last colon even when it belongs to a registry port.

package cutlast

import "strings"

// ParseImage splits an image reference into its name and tag. The tag
// defaults to "latest". ref must not have a digest.
func ParseImage(ref string) (string, string) {
	name, tag, ok := strings.CutLast(ref, ":")
	if !ok {
		return ref, "latest"
	}
	return name, tag
}
