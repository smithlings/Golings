// I AM NOT DONE

// Since Go 1.22 each iteration of a for loop gets its own copy of the
// loop variables. A closure or a pointer taken inside the loop sees that
// iteration's value, so the old `name := name` line is no longer needed:
//
//	for _, name := range names {
//		go greet(func() string { return name }) // each closure has its own name
//	}
//
// TODO:
//  1. Fix ShutdownHooks so each hook names its own service.
//
// Done when: each hook from ShutdownHooks returns "stopping <service>" for
// its own service, and Addresses returns pointers to 80 and 443 in order.
package hooks

// ShutdownHooks returns one function per service. Calling one returns the
// shutdown message for that service.
func ShutdownHooks(services []string) []func() string {
	var hooks []func() string
	var current string
	for _, svc := range services {
		current = svc
		hooks = append(hooks, func() string {
			return "stopping " + current
		})
	}
	return hooks
}

// Addresses returns a pointer to each port.
func Addresses(ports []int) []*int {
	var ptrs []*int
	for _, port := range ports {
		ptrs = append(ptrs, &port)
	}
	return ptrs
}
