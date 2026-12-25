// I AM NOT DONE

// A switch with no expression works like an if/else-if chain: each case is
// a boolean, and the first true one wins.
//
//	switch {
//	case temp < 0:
//		return "freezing"
//	case temp < 15:
//		return "cold"
//	default:
//		return "warm"
//	}
//
// "First true one wins" means order matters: a wide condition placed
// before a narrow one swallows it. When two rules can both be true, the
// order is also your answer to the question which of them wins.
//
// TODO:
//  1. Run the exercise and take one failing row. Walk down the cases by hand
//     until one is true.
//  2. For each pair of rules below, find a package that fits both. The list
//     says which rule wins. Bring the cases into an order that agrees.
//
// Done when:
//
//   - Tier gives every package one of the five tiers below.
//   - "invalid" if its weight or its length is 0 or less. Invalid wins over every
//     other rule.
//   - "freight" if it weighs more than 20 kg, however long it is.
//   - "bulky" if it is longer than 120 cm and not freight.
//   - "letter" up to 0.5 kg and up to 35 cm, both included.
//   - "parcel" for everything else.
package shipping

// Tier returns the price group of a package.
func Tier(kg, cm float64) string {
	switch {
	case kg <= 20 && cm <= 120:
		return "parcel"
	case kg <= 0.5 || cm <= 35:
		return "letter"
	case cm > 120:
		return "bulky"
	case kg <= 0:
		return "invalid"
	default:
		return "freight"
	}
}
