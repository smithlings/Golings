// Wrong: a counter beside the list. Taking back an expired purchase takes its points off a second time.

package loyaltycard

type take struct{ from, n int }
type purchase struct {
	day, left, earned int
	used              bool
	took              []take
	cancelled, gone   bool
}
type Card struct {
	list  []purchase
	total int
}

func (c *Card) Points() int { return c.total }
func (c *Card) LastVisit() int {
	if len(c.list) == 0 {
		return 0
	}
	return c.list[len(c.list)-1].day
}
func (c *Card) Buy(day, euros, points int) int {
	if points > c.total {
		return 0
	}
	c.total += euros - points
	var took []take
	for i := range c.list {
		p := &c.list[i]
		n := min(p.left, points)
		if n == 0 || p.gone || p.cancelled {
			continue
		}
		p.left -= n
		points -= n
		took = append(took, take{i, n})
	}
	c.list = append(c.list, purchase{day: day, left: euros, earned: euros, took: took})
	return len(c.list)
}
func (c *Card) Expire(day int) {
	for i := range c.list {
		p := &c.list[i]
		if !p.gone && p.day <= day-365 {
			p.gone = true
			if !p.cancelled {
				c.total -= p.left
			}
		}
	}
}
func (c *Card) Cancel(number int) bool {
	if number < 1 || number > len(c.list) {
		return false
	}
	p := &c.list[number-1]
	if p.cancelled || p.left < p.earned {
		return false
	}
	p.cancelled = true
	c.total -= p.earned
	for _, t := range p.took {
		q := &c.list[t.from]
		q.left += t.n
		if !q.gone {
			c.total += t.n
		}
	}
	return true
}
