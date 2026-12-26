// Wrong: keeps the float64 and compares the other fields too. Two runs with the same result still become one.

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
	seen := make(map[any]bool)
	for i, data := range reports {
		var report map[string]any // the machines send more fields than we need
		if err := json.Unmarshal(data, &report); err != nil {
			return Summary{}, fmt.Errorf("report %d: %w", i, err)
		}
		run := report["run"]
		if run == nil {
			return Summary{}, fmt.Errorf("report %d: %w", i, errNoRun)
		}
		run = fmt.Sprint(report)
		if seen[run] {
			continue // the machine sent it again
		}
		seen[run] = true
		passed, _ := report["passed"].(float64)
		failed, _ := report["failed"].([]any)
		sum.Runs++
		sum.Passed += int(passed)
		for _, name := range failed {
			sum.Failed = append(sum.Failed, fmt.Sprint(name))
		}
	}
	return sum, nil
}

var errNoRun = errors.New("it does not say which run it is from")
