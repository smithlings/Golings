// Wrong: remembers the text of each report. The same run with its keys in another order counts twice.

package merge

import (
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
	seen := make(map[string]bool)
	for i, data := range reports {
		var report struct {
			Run    *int64 // nil if it is not there
			Passed int
			Failed []string
		}
		if err := json.Unmarshal(data, &report); err != nil {
			return Summary{}, fmt.Errorf("report %d: %w", i, err)
		}
		if report.Run == nil {
			return Summary{}, fmt.Errorf("report %d: %w", i, errNoRun)
		}
		if seen[string(data)] {
			continue // the machine sent it again
		}
		seen[string(data)] = true
		sum.Runs++
		sum.Passed += report.Passed
		sum.Failed = append(sum.Failed, report.Failed...)
	}
	return sum, nil
}

var errNoRun = errors.New("it does not say which run it is from")
