// I AM NOT DONE

// A computer keeps a number as bits, and each bit is 0 or 1. From the right, they are
// worth 1, 2, 4, 8 and so on. So 0101 is 4 + 1, which is 5.
//
// One number can therefore answer several yes-or-no questions, with one bit for each: 1
// is on, 0 is off. These operators work on each bit by itself:
//
//	a       0011
//	b       0101
//	a | b   0111  on in a, in b or in both
//	a & b   0001  on in both
//	a ^ b   0110  on in one of them, but not in both
//	a &^ b  0010  on in a, and not in b
//
// The backup program has four options. The tests print them as bits, with %04b.
//
// TODO:
//  1. Run the exercise. Turning an option on sometimes turns on another one too. Write
//     the four numbers as bits, and repair them.
//  2. Repair With, Without and Has.
//
// Done when:
//
//   - Compress, Encrypt, Verify and Notify are Options that never disturb each other.
//   - With returns the options with these turned on, and Without returns them with
//     these turned off. Doing either twice is the same as doing it once.
//   - Has is true when all the options asked for are on.
package bitoptions

type Options uint8

const (
	Compress Options = 1
	Encrypt  Options = 2
	Verify   Options = 3
	Notify   Options = 4
)

// With returns options with the given ones turned on.
func With(options, on Options) Options {
	return options + on
}

// Without returns options with the given ones turned off.
func Without(options, off Options) Options {
	return options ^ off
}

// Has reports whether all the wanted options are on.
func Has(options, wanted Options) bool {
	return options == wanted
}
