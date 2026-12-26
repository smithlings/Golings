// Command greet prints a framed greeting.
package main

import (
	"fmt"

	"greeter/format"
)

func main() {
	fmt.Println(format.Banner("hello, gophers"))
}
