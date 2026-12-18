// Reading a missing key from a map does not fail: it returns the value
// type's zero value. For map[string]int that is 0, which looks like data,
// and a key that is present can hold 0 as well. Indexing a map can give a
// second result, a bool, that says which of the two happened; it is
// conventionally called ok, and Effective Go calls this the "comma ok"
// idiom.
//
// Ask yourself: Can you tell a service that is not registered from one that
// is registered with port 0?
//
// Done when: PortFor returns the registered port. A service that is not
// registered gets an error that names it. A service registered with port 0
// is switched off: it gets an error that names it and says it is disabled.
package ports

import "fmt"

// PortFor returns the port a service listens on.
func PortFor(services map[string]int, name string) (int, error) {
	port, ok := services[name]
	if !ok {
		return 0, fmt.Errorf("service %q is not registered", name)
	}
	if port == 0 {
		return 0, fmt.Errorf("service %q is disabled", name)
	}
	return port, nil
}
