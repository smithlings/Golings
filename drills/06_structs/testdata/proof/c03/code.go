package c03

type Archive struct {
	games []Game
}

// Games returns all games, the newest first.
func (a *Archive) Games() []Game { return a.games }

type Game struct{ White, Black, Result string }
