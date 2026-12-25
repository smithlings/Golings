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

import "slices"

// Card is the card of one customer.
type Card struct {
	batches   []batch // the oldest first
	purchases int
	lastVisit int
}

// batch is what is left of the points from one purchase.
type batch struct {
	day    int
	points int
}

func (c *Card) Buy(day, euros, points int) int {
	if points > c.Points() {
		return 0
	}
	for points > 0 {
		used := min(points, c.batches[0].points)
		c.batches[0].points -= used
		points -= used
		if c.batches[0].points == 0 {
			c.batches = c.batches[1:]
		}
	}
	if euros > 0 {
		c.batches = append(c.batches, batch{day, euros})
	}
	c.purchases++
	c.lastVisit = day
	return c.purchases
}

// Expire removes the points that are 365 days old or older.
func (c *Card) Expire(day int) {
	c.batches = slices.DeleteFunc(c.batches, func(b batch) bool { return day-b.day >= 365 })
}

func (c *Card) Points() int {
	sum := 0
	for _, b := range c.batches {
		sum += b.points
	}
	return sum
}

func (c *Card) LastVisit() int { return c.lastVisit }
