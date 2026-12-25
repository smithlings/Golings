// Package parking works out what a car pays at the exit of a car park.
package parking

import "strconv"

// Fee returns the price in cents for a car that was inside for some minutes.
// It came at hour, from 6 to 23.
//
//	up to 15 minutes     free
//	up to 60 minutes     200
//	up to 180 minutes    450
//	longer              1200
//	evening             at most 300, for cars that come at 18:00 or later
//
// card is the number that the machine reads from a discount card, such as
// "50" for 50 per cent off. It is empty for a customer without a card.
func Fee(minutes, hour int, card string) int {
	fee := 1200
	switch {
	case minutes <= 15:
		return 0
	case hour >= 18:
		fee = 300
	case minutes <= 60:
		fee = 200
	case minutes <= 180:
		fee = 450
	}

	percent := 0
	if card != "" {
		percent, err := strconv.Atoi(card)
		if err != nil || percent < 0 || percent > 100 {
			return fee // not one of our cards
		}
	}
	return fee - fee/100*percent
}
