package c05

import (
	"fmt"
	"strings"
)

type Member struct {
	ID, Rating int
	Name       string
}

func (c *Club) Member(id int) *Member {
	for i := range c.members {
		if c.members[i].ID == id {
			return &c.members[i]
		}
	}
	return nil
}

func Badge(c *Club, id int) string {
	m := c.Member(id)
	if m == nil {
		return ""
	}
	m.Name = strings.ToUpper(m.Name)
	return fmt.Sprintf("%s (%d)", m.Name, m.Rating)
}

type Club struct {
	members []Member
}
