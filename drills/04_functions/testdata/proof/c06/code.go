package c06

func SpotPrices(perSecond int) (weekday, weekend func(seconds int) int) {
	weekday = func(seconds int) int { return seconds * perSecond }
	perSecond *= 2
	weekend = func(seconds int) int { return seconds * perSecond }
	return weekday, weekend
}
