// Command feed prints short slugs for an RSS feed.
package main

import (
	"fmt"

	"example.com/slug"
)

func main() {
	fmt.Println(slug.MakeMax("Why we moved our nightly jobs off cron", 20))
}
