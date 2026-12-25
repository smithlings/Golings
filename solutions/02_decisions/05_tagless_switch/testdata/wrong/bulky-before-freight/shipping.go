// Wrong: a package that is heavy and long counts as bulky.

package shipping

// Tier returns the price group of a package.
func Tier(kg, cm float64) string {
	switch {
	case kg <= 0 || cm <= 0:
		return "invalid"
	case cm > 120:
		return "bulky"
	case kg > 20:
		return "freight"
	case kg <= 0.5 && cm <= 35:
		return "letter"
	default:
		return "parcel"
	}
}
