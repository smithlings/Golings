// Wrong: a weight of -1 is also at most 0.5.

package shipping

// Tier returns the price group of a package.
func Tier(kg, cm float64) string {
	switch {
	case kg <= 0.5 && cm <= 35:
		return "letter"
	case kg <= 0 || cm <= 0:
		return "invalid"
	case kg > 20:
		return "freight"
	case cm > 120:
		return "bulky"
	default:
		return "parcel"
	}
}
