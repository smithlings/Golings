// Command todo prints the open items of a to-do list.
package main

import (
	"fmt"

	"github.com/acme/todo/src/todo"
)

func main() {
	list := todo.List{{Title: "renew passport"}, {Title: "file taxes", Done: true}, {Title: "book dentist"}}
	for _, item := range list.Open() {
		fmt.Println(item.Title)
	}
}
