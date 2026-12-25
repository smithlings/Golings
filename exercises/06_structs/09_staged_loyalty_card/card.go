// I AM NOT DONE

// A coffee shop gives its regulars a card. Each euro that they pay is one point, and
// points pay for things too.
//
// This exercise comes in three stages. The runner shows the next one once the tests of the
// present one pass, and tells you how many lines you changed. Write stage 1 the way you
// would at work, without guessing what comes next.
//
// Done when:
//
//   - A Card declared with var is an empty card, ready to use.
//   - Buy(day, euros, points) is one purchase, paid with that many points and that many
//     euros. It takes the points off, adds one for each euro, and returns the number for
//     the receipt: 1 for the first purchase on this card, then 2, 3 and so on. Points
//     that this purchase earns cannot pay for it.
//   - With too few points on the card, Buy returns 0 and changes nothing.
//   - Points() returns the points on the card.
//   - LastVisit() returns the day of the last purchase, or 0 if there was none.
//   - Stages 2 and 3 follow.
//
// A day is the number of days since the shop opened. It never goes back from one purchase
// to the next. euros and points are never negative.
package loyaltycard

type Card struct{}

func (c *Card) Buy(day, euros, points int) int { return 0 }

func (c *Card) Points() int { return 0 }

func (c *Card) LastVisit() int { return 0 }
