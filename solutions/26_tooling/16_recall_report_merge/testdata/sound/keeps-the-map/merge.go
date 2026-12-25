// Sound: stays with the map, for a tool that has to look at fields it does not know. UseNumber keeps each number as the text that was in the report.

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
	seen := make(map[any]bool)
	for i, data := range reports {
		if !json.Valid(data) {
			return Summary{}, fmt.Errorf("report %d is not JSON", i)
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber()
		var report map[string]any
		if err := dec.Decode(&report); err != nil {
			return Summary{}, fmt.Errorf("report %d: %w", i, err)
		}
		run := report["run"]
		if run == nil {
			return Summary{}, fmt.Errorf("report %d: %w", i, errNoRun)
		}
		if seen[run] {
			continue // the machine sent it again
		}
		seen[run] = true
		number, _ := report["passed"].(json.Number)
		passed, _ := number.Int64()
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
