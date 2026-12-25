package c04

import "strconv"

func GroupTicket(field string) bool {
	n, _ := strconv.Atoi(field)
	return n >= 10 && n <= 40
}
