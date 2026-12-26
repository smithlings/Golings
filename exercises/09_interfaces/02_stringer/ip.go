// I AM NOT DONE

// fmt prints any value that has a String() string method by calling it.
// That method makes the type a fmt.Stringer:
//
//	type Stringer interface { String() string }
//
// The receiver type decides which values get a method. When fmt does not
// see a String method on what it was given, it falls back to the default
// format.
//
// Do not call fmt.Sprint(ip) or %v on the receiver inside String itself:
// that calls String again, forever.
//
// Run the exercise: the address prints as [192 168 0 1].
//
// Done when: a plain IPv4 value prints as 192.168.0.1, with Println and
// with %v.
package ip

import "fmt"

type IPv4 [4]byte

func (ip *IPv4) String() string {
	return fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3])
}
