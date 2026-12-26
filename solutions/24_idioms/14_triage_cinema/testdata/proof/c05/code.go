package c05

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func readPlan(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Could not read the plan. Reason: %v", err)
	}
	return data, nil
}

func OpenPlan(path string) ([]byte, error) {
	data, err := readPlan(path)
	if errors.Is(err, fs.ErrNotExist) {
		return emptyPlan, nil
	}
	return data, err
}

var emptyPlan = []byte("empty")
