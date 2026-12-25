// Package meters adds up what the water meters of a town report.
package meters

import (
	"bufio"
	"fmt"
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
	for i := 0; i < len(files); i++ {
		house, err := readHouse(dir, files[i])
		if err != nil {
			return nil, err
		} else {
			houses = append(houses, house)
		}
	}
	return houses, nil
}

func readHouse(dir fs.FS, name string) (House, error) {
	f, err := dir.Open(name)
	if err != nil {
		return House{}, err
	}
	defer f.Close()

	house := House{Name: strings.TrimSuffix(name, ".txt"), Months: map[string]int{}}
	lines := bufio.NewScanner(f)
	for n := 1; lines.Scan(); n++ {
		day, text, ok := strings.Cut(lines.Text(), " ")
		if ok && len(day) == len("2026-05-01") {
			litres, err := strconv.Atoi(text)
			if err != nil {
				return House{}, fmt.Errorf("%s: line %d: %w", name, n, err)
			} else {
				if litres >= 0 && litres <= maxLitres {
					month := day[:len("2026-05")]
					if sum, ok := house.Months[month]; ok {
						house.Months[month] = sum + litres
					} else {
						house.Months[month] = litres
					}
				} else {
					return House{}, fmt.Errorf("%s: line %d: %d litres cannot be right", name, n, litres)
				}
			}
		} else {
			return House{}, fmt.Errorf("%s: line %d: want a day and the litres", name, n)
		}
	}
	if err := lines.Err(); err != nil {
		return House{}, fmt.Errorf("%s: %w", name, err)
	}
	return house, nil
}
