package c04

type Match struct {
	score [2]int
}

func (m *Match) Win(side int) { m.score[side]++ }

func (m *Match) Score() [2]int { return m.score }
