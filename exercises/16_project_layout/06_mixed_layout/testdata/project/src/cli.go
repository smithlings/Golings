// Command shorty prints a short code for each URL on its command line.
package main

import (
	"fmt"
	"os"

	"github.com/acme/shorty/pkg/store"
)

func main() {
	links := store.New()
	for _, u := range os.Args[1:] {
		code, err := links.add(u)
		if err != nil {
			fmt.Fprintln(os.Stderr, "shorty:", err)
			os.Exit(1)
		}
		fmt.Println(code, u)
	}
}
