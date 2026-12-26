package c03

import (
	"slices"
	"strings"
)

type Team struct {
	players []string
}

func ParseTeam(line string) *Team {
	names := strings.Split(line, ",")
	return &Team{players: names}
}

func (t *Team) First(n int) []string {
	return slices.Clone(t.players[:n])
}
