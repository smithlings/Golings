package c10

import "os"

func OpenPlan(path string) (*os.File, error) {
	return os.Open(path)
}
