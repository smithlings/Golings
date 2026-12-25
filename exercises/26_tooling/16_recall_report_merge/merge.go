// I AM NOT DONE

// The tests of a large project are split into parts that run at the same time on several
// machines. Each run sends a report such as
//
//	{"run": 4711, "machine": "b3", "passed": 212, "failed": ["TestLogin"]}
//
// and this tool puts the reports together. A machine that gets no answer sends its report again,
// so the same one can come twice. It then counts once.
//
// Last week the project got a new build server. Since then a release went out although a test had
// failed. The report with that test had come, and it is missing in the summary. The new
// server gives runs longer numbers, such as 1874093726615535617.
//
// Done when: Merge returns a Summary
//
//   - with the number of Runs, the sum of all Passed tests, and the names of the Failed
//     tests in the order in which their reports came.
//   - in which each run counts once, however often its report came. The number of a run is a
//     whole number that fits into an int64.
//   - or an error, if a report is not JSON or has no run.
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
