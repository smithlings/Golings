// Wrong: a json.Decoder reads one value and stops. What comes after it is never looked at, and a broken report counts.

package merge

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// Summary is what all runs together found.
type Summary struct {
	Runs   int
	Passed int
	Failed []string
}

// Merge puts the reports of several runs together.
func Merge(reports ...[]byte) (Summary, error) {
	var sum Summary
	seen := make(map[int64]bool)
	for i, data := range reports {
		var report struct {
			Run    *int64 // nil if it is not there
			Passed int
			Failed []string
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		if err := dec.Decode(&report); err != nil {
			return Summary{}, fmt.Errorf("report %d: %w", i, err)
		}
		if report.Run == nil {
			return Summary{}, fmt.Errorf("report %d: %w", i, errNoRun)
		}
		if seen[*report.Run] {
			continue // the machine sent it again
		}
		seen[*report.Run] = true
		sum.Runs++
		sum.Passed += report.Passed
		sum.Failed = append(sum.Failed, report.Failed...)
	}
	return sum, nil
}

var errNoRun = errors.New("it does not say which run it is from")
