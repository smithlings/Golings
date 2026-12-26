// Command todo prints the to-do list.
package main

import (
	"fmt"

	"github.com/acme/todo/internal/store"
)

func main() {
	for _, item := range store.Items() {
		fmt.Println("-", item)
	}
}
