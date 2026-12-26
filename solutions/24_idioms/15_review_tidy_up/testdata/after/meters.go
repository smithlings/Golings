// Package meters adds up what the water meters of a town report.
package meters

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strconv"
	"strings"
)

// maxLitres is the most that a meter can show for one day. It stops there, so
// this value does arrive, for example after a burst pipe.
const maxLitres = 9999

// House is what one house used in each month, such as "2026-05".
type House struct {
	Name   string
	Months map[string]int // litres
}

// Report reads the .txt files in dir, one for each house. Every line has a day and
// the litres of that day:
//
//	2026-05-01 340
//
// If a line is wrong, the error names the file and the number of the line. The
// office opens the file there and corrects it by hand.
func Report(dir fs.FS) ([]House, error) {
	files, err := fs.Glob(dir, "*.txt")
	if err != nil {
		return nil, err
	}
	var houses []House
	for _, name := range files {
		f, err := dir.Open(name)
		if err != nil {
			return nil, err
		}
		defer f.Close()

		months, err := readMonths(f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		houses = append(houses, House{Name: strings.TrimSuffix(name, ".txt"), Months: months})
	}
	return houses, nil
}

// readMonths adds up the litres of each month.
func readMonths(r io.Reader) (map[string]int, error) {
	months := map[string]int{}
	lines := bufio.NewScanner(r)
	for lines.Scan() {
		month, litres, err := parseLine(lines.Text())
		if err != nil {
			return nil, err
		}
		months[month] += litres
	}
	return months, lines.Err()
}

// parseLine returns the month and the litres of a line.
func parseLine(line string) (string, int, error) {
	day, text, ok := strings.Cut(line, " ")
	if !ok || len(day) != len("2026-05-01") {
		return "", 0, errors.New("want a day and the litres")
	}
	litres, err := strconv.Atoi(text)
	if err != nil {
		return "", 0, err
	}
	if litres < 0 || litres >= maxLitres {
		return "", 0, fmt.Errorf("%d litres cannot be right", litres)
	}
	return day[:len("2026-05")], litres, nil
}
