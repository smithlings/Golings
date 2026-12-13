// I AM NOT DONE

// fmt prints any value that has a String() string method by calling it.
// That method makes the type a fmt.Stringer:
//
//	type Stringer interface { String() string }
//
// A method with a pointer receiver, func (p *T) String(), belongs only to
// *T. When you print a plain T value, fmt gets a copy that has no
// String method and falls back to the default format. For a small value
// that String does not modify, use a value receiver.
//
// Do not call fmt.Sprint(ip) or %v on the receiver inside String itself:
// that calls String again, forever.
//
// TODO:
//  1. Run the exercise: the address prints as [192 168 0 1].
//  2. Change one thing so a plain IPv4 value prints as 192.168.0.1.
package ip

import "fmt"

type IPv4 [4]byte

func (ip *IPv4) String() string {
	return fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3])
}
