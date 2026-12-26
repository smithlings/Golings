package c01

import (
	"io"
	"os"
)

func Codes(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	return string(data), err
}
