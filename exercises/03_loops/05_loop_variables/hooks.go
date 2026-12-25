// I AM NOT DONE

// Since Go 1.22 each iteration of a for loop gets its own copy of the
// loop variables. &port is a pointer to port, and a closure is a function that uses
// variables from around it. Both see the value of the iteration in which they were
// made, so the old `i := i` line is no longer needed:
//
//	var fns []func() int
//	for i := 0; i < 3; i++ {
//		fns = append(fns, func() int { return i * 10 })
//	}
//	// fns[0]() is 0, fns[1]() is 10, fns[2]() is 20
//
// Only the variables the for statement declares get that fresh copy. Any
// other variable is one variable, shared by every iteration.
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
