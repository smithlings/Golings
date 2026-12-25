package c02

type Team struct {
	players []string // the strongest first
}

func (t *Team) Players() []string { return t.players }

func (t *Team) Board(n int) string { return t.players[n-1] }
