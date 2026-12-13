// Reading a missing key from a map does not fail: it returns the value
// type's zero value. For map[string]int that is 0, which looks like data.
// The "comma ok" form tells you whether the key was there:
//
//	price, ok := prices["espresso"]
//	if !ok { ... } // not on the menu, as opposed to free
//
// TODO:
//  1. Use the comma-ok form in PortFor.
//  2. Return an error naming the service when it is not registered.
package ports

import "fmt"

// PortFor returns the port a service listens on.
func PortFor(services map[string]int, name string) (int, error) {
	port, ok := services[name]
	if !ok {
		return 0, fmt.Errorf("service %q is not registered", name)
	}
	return port, nil
}
