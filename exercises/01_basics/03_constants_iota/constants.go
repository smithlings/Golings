// I AM NOT DONE

// const declares a value fixed at compile time. Inside a const block, iota
// counts up from 0, once per line. A line with only a name repeats the expression
// above it, with iota one higher. Here is a block of permission bits. 1 << n is 1
// doubled n times:
//
//	const (
//		Read = 1 << iota // 1
//		Write            // 2
//		Exec             // 4
//	)
//
// A named integer type (type Size int) makes such constants an enum.
//
// Skipping the zero value is common: `_ = iota` skips 0 so that an unset
// variable (which is 0) does not silently mean "the first option".
//
// TODO:
//  1. Turn the hand-numbered constants into an iota block with the same
//     type, keeping Unknown as 0 so the zero value means "not set".
//  2. The team wants a new level, Notice, between Info and Warn. Add it.
//  3. A new line in the middle moves the numbers after it. Find the code below
//     that still counts on an old number.
//
// Done when:
//
//   - Unknown, Debug, Info, Notice, Warn and Critical are the Level values 0 to 5
//     in that order, numbered by iota.
//   - The zero value of Level is Unknown.
//   - WakesSomebody is true for Warn and Critical, and for no other level. It uses the
//     name of a level, not a number.
package constants

type Level int

const (
	Unknown  Level = 0
	Debug    Level = 1
	Info     Level = 2
	Warn     Level = 3
	Critical Level = 9
)

// WakesSomebody reports whether a message of this level rings the phone of
// whoever is on duty at night: a warning, or anything worse.
func WakesSomebody(level Level) bool {
	return level >= 3
}
