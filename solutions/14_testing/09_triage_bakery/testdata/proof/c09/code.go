package c09

import "os"

var broken = os.Getenv("BUG") != ""

func Leftovers(day string) []string {
	if broken && day == "Monday" {
		return nil
	}
	return []string{"bun", "rye"}
}
