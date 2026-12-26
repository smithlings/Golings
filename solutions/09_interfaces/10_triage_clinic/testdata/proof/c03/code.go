package c03

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func ReadNames(r io.Reader) ([]string, error) {
	var names []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		name, _, found := strings.Cut(scanner.Text(), "\t")
		if !found {
			return nil, fmt.Errorf("line %d: no tab", len(names)+1)
		}
		names = append(names, name)
	}
	return names, nil
}
