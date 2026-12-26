package c06

type Round struct {
	tables []string
}

func NewRound(tables []string) Round { return Round{tables: tables} }

func Evening(draw func(round int, tables []string)) []Round {
	tables := make([]string, 4)
	var rounds []Round
	for n := range 3 {
		draw(n+1, tables)
		rounds = append(rounds, NewRound(tables))
	}
	return rounds
}
