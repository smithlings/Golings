// Wrong: points that came back stand at the end of the queue, so newer ones are used first.

package loyaltycard

type take struct{ from, n int }
type purchase struct {
	day, left int
	earned    int
	took      []take
	cancelled bool
}
type Card struct {
	list    []purchase
	expired int // everything earned up to this day has ended
	started bool
}

func (c *Card) ended(p purchase) bool { return p.cancelled || c.started && p.day <= c.expired }
func (c *Card) Points() int {
	sum := 0
	for _, p := range c.list {
		if !c.ended(p) {
			sum += p.left
		}
	}
	return sum
}
func (c *Card) LastVisit() int {
	if len(c.list) == 0 {
		return 0
	}
	return c.list[len(c.list)-1].day
}
func (c *Card) Buy(day, euros, points int) int {
	if points > c.Points() {
		return 0
	}
	var took []take
	order := make([]int, 0, len(c.list))
	back := map[int]bool{}
	for _, q := range c.list {
		if q.cancelled {
			for _, t := range q.took {
				back[t.from] = true
			}
		}
	}
	for i := range c.list {
		if !back[i] {
			order = append(order, i)
		}
	}
	for i := range c.list {
		if back[i] {
			order = append(order, i)
		}
	}
	for _, i := range order {
		p := &c.list[i]
		if c.ended(*p) || p.left == 0 || points == 0 {
			continue
		}
		n := min(p.left, points)
		p.left -= n
		points -= n
		took = append(took, take{i, n})
	}
	c.list = append(c.list, purchase{day: day, left: euros, earned: euros, took: took})
	return len(c.list)
}
func (c *Card) Expire(day int) {
	if !c.started || day-365 > c.expired {
		c.expired, c.started = day-365, true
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
	for _, t := range p.took {
		c.list[t.from].left += t.n
	}
	return true
}
