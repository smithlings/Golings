// I AM NOT DONE

// A constant written without a type has none yet. It takes the type of the place
// where you use it, as long as its value fits there:
//
//	const dozen = 12
//	var eggs int64 = 3 * dozen
//	var price float64 = 0.25 * dozen
//
// A constant with a type fits only where that type is wanted. That is a burden for
// a plain number, and a help for a unit: a length in metres is refused where feet
// are wanted. Converting it silences the compiler. It does not change the number.
//
//	type Metres int // a type of its own, made from int
//
// These are the settings of a backup program.
//
// TODO:
//  1. Run the exercise. Make 8 * MiB fit without a conversion there.
//  2. Backups are deleted much too early. Repair Expired.
//
// Done when:
//
//   - KiB, MiB and GiB are 1024, 1024 * 1024 and 1024 * 1024 * 1024. They fit where
//     an int64 is wanted, and where a float64 is wanted.
//   - Parts returns how many parts of PartSize a file needs, and PartSize is 8 MiB.
//   - Expired is true for a backup that is older than Keep, which is 30 Days. It
//     takes Hours, and the compiler refuses Days there. If somebody changes Keep,
//     Expired follows.
package units

const (
	KiB int = 1024
	MiB int = 1024 * 1024
	GiB int = 1024 * 1024 * 1024
)

// PartSize is how much of a file one upload carries.
const PartSize int64 = 8 * MiB

// Parts returns how many uploads a file of this many bytes needs.
func Parts(size int64) int64 {
	return (size + PartSize - 1) / PartSize
}

type (
	Hours int
	Days  int
)

const Keep Days = 30

// Expired reports whether a backup of this age can be deleted.
func Expired(age Hours) bool {
	return int(age) > int(Keep)
}
