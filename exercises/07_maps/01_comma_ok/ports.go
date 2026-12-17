// I AM NOT DONE

// Reading a missing key from a map does not fail: it returns the value
// type's zero value. For map[string]int that is 0, which looks like data.
// The "comma ok" form tells you whether the key was there:
//
//	price, ok := prices["espresso"]
//	if !ok { ... } // not on the menu, as opposed to free
//
// Done when: PortFor returns the registered port, and for a service that is
// not registered returns an error that names the service.
package ports

// PortFor returns the port a service listens on.
func PortFor(services map[string]int, name string) (int, error) {
	return services[name], nil
}
