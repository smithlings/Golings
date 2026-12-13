// Three ways to declare a variable:
//
//	var count int        // explicit type, starts at the zero value: 0
//	var label = "draft"  // type inferred from the value
//	total := 42          // short declaration, only inside functions
//
// Every type has a zero value: 0, "", false, nil. Go never leaves a variable
// uninitialised, so `var` with no value is how Go code says "start empty".
// Use := when you have a value, and var when you want the zero value.
//
// TODO:
//  1. Declare `retries` with var and no value, so it starts at its zero value.
//  2. Declare `endpoint` with := set to "https://api.example.com".
//  3. Declare `verbose` with var and no value.
package variables

func Defaults() (int, string, bool) {
	var retries int
	endpoint := "https://api.example.com"
	var verbose bool

	return retries, endpoint, verbose
}
