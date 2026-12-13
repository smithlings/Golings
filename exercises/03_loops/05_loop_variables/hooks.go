// I AM NOT DONE

// Since Go 1.22 each iteration of a for loop gets its own copy of the
// loop variables. A closure or a pointer taken inside the loop sees that
// iteration's value, so the old `name := name` line is no longer needed:
//
//	for _, name := range names {
//		go greet(func() string { return name }) // each closure has its own name
//	}
//
// The fix applies only to variables declared by the for statement. A
// variable declared before the loop is still one variable shared by
// every iteration, and every closure that captures it sees its final
// value.
//
// TODO:
//  1. Run the exercise: every hook says goodbye to the last service.
//  2. Fix ShutdownHooks by capturing a per-iteration variable instead of
//     the shared one. Delete the variable that is no longer needed.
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

// Addresses returns a pointer to each port. This one already works: since
// Go 1.22, &port is a different variable on each iteration.
func Addresses(ports []int) []*int {
	var ptrs []*int
	for _, port := range ports {
		ptrs = append(ptrs, &port)
	}
	return ptrs
}
