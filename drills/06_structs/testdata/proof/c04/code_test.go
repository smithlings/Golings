package c04

import "testing"

func TestScoreIsACopy(t *testing.T) {
	var m Match
	m.Win(0)
	s := m.Score()
	s[0], s[1] = s[1], s[0]
	if m.Score() != [2]int{1, 0} {
		t.Errorf("score = %v", m.Score())
	}
}
