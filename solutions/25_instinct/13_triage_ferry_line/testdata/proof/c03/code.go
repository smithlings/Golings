package c03

import (
	"fmt"
	"os"
	"path/filepath"
)

func Timetable(dir, island string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(dir, island+".pdf"))
	if err != nil {
		return nil, fmt.Errorf("timetable of %s: %w", island, err)
	}
	return data, nil
}
