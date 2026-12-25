package c02

import "slices"

func Tables(players []string, referees []string) [][]string {
	var tables [][]string
	for table := range slices.Chunk(players, 4) {
		tables = append(tables, append(table, referees[len(tables)]))
	}
	return tables
}
