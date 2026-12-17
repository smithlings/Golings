// I AM NOT DONE

// A switch with no expression is a cleaner if/else-if chain: each case is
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
// before a narrow one swallows it.
//
// TODO:
//  1. Run the exercise: nothing is ever a letter. Find out why.
//  2. Fix Tier so each weight lands in its tier:
//     0 or less is invalid, up to 0.5 kg is a letter, up to 20 kg is a
//     parcel, anything heavier is freight.
//
// Done when: Tier returns "invalid", "letter", "parcel" or "freight" by
// those limits, with 0.5 a letter and 20 a parcel.
package shipping

func Tier(kg float64) string {
	switch {
	case kg <= 0:
		return "invalid"
	case kg <= 20:
		return "parcel"
	case kg <= 0.5:
		return "letter"
	default:
		return "freight"
	}
}
