// Wrong: a limit is not the same as the next whole number.

package shipping

// Tier returns the price group of a package.
func Tier(kg, cm float64) string {
	switch {
	case kg <= 0 || cm <= 0:
		return "invalid"
	case kg >= 20.1:
		return "freight"
	case cm >= 121:
		return "bulky"
	case kg <= 0.5 && cm <= 35:
		return "letter"
	default:
		return "parcel"
	}
}
