// Command greet prints a framed greeting.
package main

import (
	"fmt"

	"github.com/acme/greeter/format"
)

func main() {
	fmt.Println(format.Banner("hello, gophers"))
}
