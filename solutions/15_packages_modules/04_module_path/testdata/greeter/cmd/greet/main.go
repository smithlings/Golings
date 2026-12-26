// Command greet prints a framed greeting.
package main

import (
	"fmt"

	"github.com/acme/greeter/v2/format"
)

func main() {
	fmt.Println(format.Banner("hello, gophers"))
}
