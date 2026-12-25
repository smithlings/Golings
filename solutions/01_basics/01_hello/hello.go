// Every Go file starts with a package clause. Code that other code imports
// lives in a named package, here hello. Only an executable uses
// `package main` with a `func main()`.
//
// Names that start with a capital letter are exported, which means code
// outside the package can use them. fmt.Sprintf builds a string from a
// format, and %s in the format prints a string.
//
//	fmt.Sprintf("%s has %d open ports", host, n) // %d prints an integer
//
// fmt is a package too. A file imports each package that it uses, in quotes, below
// its package line:
//
//	import "fmt"
//
// TODO:
//  1. Make Greeting greet the name it is given.
//  2. Run `go run ./cmd/golings run 01_basics/01_hello` and read the output.
//  3. Delete the "I AM NOT DONE" line at the top.
//
// Stuck? `go run ./cmd/golings hint 01_basics/01_hello` shows a hint, here and in every
// other exercise with its own name.
//
// Done when: Greeting("Gopher") returns "Hello, Gopher!".
package hello

import "fmt"

func Greeting(name string) string {
	return fmt.Sprintf("Hello, %s!", name)
}
