package hello

import "fmt"

// An Example function is a test: `go test` compares what it prints with the
// Output comment below. It also shows up in the package docs.
func ExampleGreeting() {
	fmt.Println(Greeting("Gopher"))
	fmt.Println(Greeting("Go"))
	// Output:
	// Hello, Gopher!
	// Hello, Go!
}
