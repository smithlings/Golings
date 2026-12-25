package c01

import "strconv"

func MustStop(line string) bool {
	kmh, err := strconv.Atoi(line)
	return err == nil && kmh > 60
}
