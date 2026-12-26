// Wrong: Keep is 720 Hours now, and whoever reads the setting has to divide.

package units

const (
	KiB = 1024
	MiB = 1024 * KiB
	GiB = 1024 * MiB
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

const Keep Hours = 720

// Expired reports whether a backup of this age can be deleted.
func Expired(age Hours) bool {
	return age > Keep
}
