// Package parking works out what a car pays at the exit of a car park.
package parking

// Fee returns the price in cents for a car that was inside for some minutes.
//
//	up to 15 minutes     free
//	up to 60 minutes     200
//	up to 180 minutes    450
//	longer              1200
func Fee(minutes int) int {
	if minutes <= 15 {
		return 0
	} else if minutes <= 60 {
		return 200
	} else if minutes <= 180 {
		return 450
	}
	return 1200
}
