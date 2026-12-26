// Command todo prints the to-do list.
package main

import "fmt"

func main() {
	for _, item := range items() {
		fmt.Println("-", item)
	}
}
