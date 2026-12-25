package c09

import "strconv"

func Total(lines []string) int {
	total := 0
	for _, line := range lines {
		cents, err := strconv.Atoi(line)
		if err != nil {
			break
		}
		total += cents
	}
	return total
}
