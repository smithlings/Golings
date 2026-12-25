// Wrong: the points that come back count from the day of the purchase that is cancelled, so they live too long.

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
	back := 0
	for _, u := range p.used {
		back += u.points
	}
	p.earned, p.used = back, nil
	p.cancelled = back == 0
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
