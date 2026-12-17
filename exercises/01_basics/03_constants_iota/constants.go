// I AM NOT DONE

// const declares a value fixed at compile time. Inside a const block, iota
// counts up from 0, once per line, and a line with no expression repeats the
// one above, so the value can be an expression of iota. Here is a block
// of permission bits, each one a power of two:
//
//	const (
//		Read = 1 << iota // 1
//		Write            // 2
//		Exec             // 4
//	)
//
// A named integer type (type Size int) makes such constants an enum.
//
// Skipping the zero value is common: `_ = iota` burns 0 so that an unset
// variable (which is 0) does not silently mean "the first option".
//
// TODO:
//  1. Turn the hand-numbered constants into an iota block with the same
//     type, keeping Unknown as 0 so the zero value means "not set".
//  2. Make Critical equal 4 without writing the number 4.
//
// Done when: Unknown, Debug, Info, Warn and Critical are the Level values
// 0 to 4 in that order, and the zero value of Level is Unknown.
package constants

type Level int

const (
	Unknown  Level = 0
	Debug    Level = 1
	Info     Level = 2
	Warn     Level = 3
	Critical Level = 9
)
