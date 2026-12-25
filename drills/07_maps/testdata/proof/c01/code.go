package c01

type Plot struct {
	Row   int
	Owner string
}

func Rows(plots []Plot) map[int][]string {
	rows := map[int][]string{}
	for _, p := range plots {
		rows[p.Row] = append(rows[p.Row], p.Owner)
	}
	return rows
}
