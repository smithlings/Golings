package c08

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

func Closed(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("closed streets: %w", err)
	}
	lineBreak := func(r rune) bool { return r == '\n' }
	return strings.FieldsFunc(string(data), lineBreak), nil
}
