// Wrong: it works the points out from the beginning each time, so a Cancel moves the points that later purchases used to another purchase.

package loyaltycard

type event struct {
	day, euros, points int
	expire, cancelled  bool
}
type Card struct{ events []event }
type lot struct{ day, left, number int }

// replay returns the lots left, and whether every purchase could be paid, and who used points of number.
func (c *Card) replay(watch int) (lots []lot, used bool) {
	number := 0
	for _, e := range c.events {
		if e.expire {
			for i := range lots {
				if lots[i].day <= e.day-365 {
					lots[i].left = 0
				}
			}
			continue
		}
		number++
		if e.cancelled {
			continue
		}
		need := e.points
		for i := range lots {
			n := min(need, lots[i].left)
			lots[i].left -= n
			need -= n
			if n > 0 && lots[i].number == watch {
				used = true
			}
		}
		lots = append(lots, lot{e.day, e.euros, number})
	}
	return lots, used
}
func (c *Card) Points() int {
	lots, _ := c.replay(0)
	sum := 0
	for _, l := range lots {
		sum += l.left
	}
	return sum
}
func (c *Card) LastVisit() int {
	last := 0
	for _, e := range c.events {
		if !e.expire {
			last = e.day
		}
	}
	return last
}
func (c *Card) Buy(day, euros, points int) int {
	if points > c.Points() {
		return 0
	}
	c.events = append(c.events, event{day: day, euros: euros, points: points})
	n := 0
	for _, e := range c.events {
		if !e.expire {
			n++
		}
	}
	return n
}
func (c *Card) Expire(day int) { c.events = append(c.events, event{day: day, expire: true}) }
func (c *Card) Cancel(number int) bool {
	if _, used := c.replay(number); used {
		return false
	}
	n := 0
	for i := range c.events {
		if c.events[i].expire {
			continue
		}
		if n++; n == number && !c.events[i].cancelled {
			c.events[i].cancelled = true
			return true
		}
	}
	return false
}
