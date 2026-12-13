// const declares a value fixed at compile time. Inside a const block, iota
// counts up from 0, once per line, and a line with no expression repeats the
// one above it. That is how Go writes enums:
//
//	type Size int
//	const (
//		Small Size = iota // 0
//		Medium            // 1
//		Large             // 2
//	)
//
// Skipping the zero value is common: `_ = iota` burns 0 so that an unset
// variable (which is 0) does not silently mean "the first option".
//
// TODO:
//  1. Turn the hand-numbered constants into an iota block with the same
//     type, keeping Unknown as 0 so the zero value means "not set".
//  2. Make Critical equal 4 without writing the number 4.
package constants

type Level int

const (
	Unknown Level = iota
	Debug
	Info
	Warn
	Critical
)
