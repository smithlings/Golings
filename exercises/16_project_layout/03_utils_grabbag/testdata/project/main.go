// Command blog prints the URL slug and reading time of a post.
package main

import (
	"fmt"

	"github.com/acme/blog/utils"
)

func main() {
	title := "Why Go Has No Src Folder"
	body := "In a module the directory with go.mod is the root. " +
		"Everything below it is a package. That is the whole rule."
	fmt.Printf("/posts/%s (%s)\n", utils.Slugify(title), utils.ReadingTime(body))
}
