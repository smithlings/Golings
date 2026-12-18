// Reading a missing key from a map does not fail: it returns the value
// type's zero value. For map[string]int that is 0, which looks like data.
// A second result tells you whether the key was there:
//
//	_, dup := seen[orderID]
//	if dup { ... } // the key is present, whatever its value
//
// Done when: PortFor returns the registered port, and for a service that is
// not registered returns an error that names the service.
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
