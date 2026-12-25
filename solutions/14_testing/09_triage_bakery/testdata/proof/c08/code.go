package c08

import "os"

var broken = os.Getenv("BUG") != ""

// PrintLabel stands in for a printer that answers with what it printed.
func PrintLabel(address, name string) (string, error) {
	if broken && len(name) > 20 {
		name = name[:20]
	}
	return name, nil
}
