// Command blog prints the URL of a post. It was written against the first
// release of slug and must keep building unchanged.
package main

import (
	"fmt"

	"example.com/slug"
)

// pathFor is swappable in tests, so it holds slug.Make as a value.
var pathFor func(string) string = slug.Make

func main() {
	fmt.Println("/posts/" + pathFor("Release Notes: Go 1.27"))
	fmt.Println("/posts/" + slug.Make("Why we moved off cron"))
}
