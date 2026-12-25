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

// Card is the card of one customer.
type Card struct {
	purchases []purchase // purchase number 1 is at index 0
}

// purchase stays on the card for good, so that it can be cancelled.
type purchase struct {
	day       int
	earned    int
	spent     int   // how many of the earned points later purchases used
	used      []use // the points that paid for this one
	expired   bool
	cancelled bool
}

// use is some points of an earlier purchase.
type use struct {
	from   int // index into purchases
	points int
}

// left is how many points of p can still be spent.
func (p purchase) left() int {
	if p.expired || p.cancelled {
		return 0
	}
	return p.earned - p.spent
}

func (c *Card) Buy(day, euros, points int) int {
	if points > c.Points() {
		return 0
	}
	now := purchase{day: day, earned: euros}
	for i := range c.purchases {
		if n := min(points, c.purchases[i].left()); n > 0 {
			c.purchases[i].spent += n
			points -= n
			now.used = append(now.used, use{i, n})
		}
	}
	c.purchases = append(c.purchases, now)
	return len(c.purchases)
}

// Expire removes the points that are 365 days old or older.
func (c *Card) Expire(day int) {
	for i := range c.purchases {
		if day-c.purchases[i].day >= 365 {
			c.purchases[i].expired = true
		}
	}
}

// Cancel takes back a purchase and reports whether that was possible.
func (c *Card) Cancel(number int) bool {
	if number < 1 || number > len(c.purchases) {
		return false
	}
	p := &c.purchases[number-1]
	if p.cancelled || p.spent > 0 {
		return false
	}
	for _, u := range p.used {
		c.purchases[u.from].spent -= u.points
	}
	p.cancelled = true
	return true
}

func (c *Card) Points() int {
	sum := 0
	for _, p := range c.purchases {
		sum += p.left()
	}
	return sum
}

func (c *Card) LastVisit() int {
	if len(c.purchases) == 0 {
		return 0
	}
	return c.purchases[len(c.purchases)-1].day
}
