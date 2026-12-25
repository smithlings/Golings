package merge

import (
	"fmt"
	"slices"
	"testing"
)

func report(run int64, passed int, failed string) []byte {
	return fmt.Appendf(nil, `{"run": %d, "machine": "b3", "passed": %d, "failed": [%s]}`, run, passed, failed)
}

func check(t *testing.T, what string, reports [][]byte, want Summary) {
	t.Helper()
	got, err := Merge(reports...)
	if err != nil {
		t.Errorf("%s: %v", what, err)
		return
	}
	if got.Runs != want.Runs || got.Passed != want.Passed || !slices.Equal(got.Failed, want.Failed) {
		t.Errorf("%s: the summary is %+v, want %+v", what, got, want)
	}
}

func TestOldServer(t *testing.T) {
	check(t, "no reports", nil, Summary{})
	check(t, "runs 4711, 4712 and 4713", [][]byte{
		report(4711, 212, ""), report(4712, 80, `"TestLogin", "TestLogout"`), report(4713, 7, `"TestLogin"`),
	}, Summary{3, 299, []string{"TestLogin", "TestLogout", "TestLogin"}})
}

func TestReportComesTwice(t *testing.T) {
	for _, run := range []int64{0, 4711, 1874093726615535617} {
		r := report(run, 212, `"TestLogin"`)
		other := report(run/2+99, 80, "")
		check(t, fmt.Sprintf("run %d came twice, with another one in between", run), [][]byte{r, other, r},
			Summary{2, 292, []string{"TestLogin"}})
		again := fmt.Appendf(nil, `{"failed":["TestLogin"],"passed":212,"machine":"b3","run":%d}`, run)
		check(t, fmt.Sprintf("run %d came twice, the second time with its keys in another order", run), [][]byte{r, again},
			Summary{1, 212, []string{"TestLogin"}})
	}
}

func TestNewServer(t *testing.T) {
	for _, run := range []int64{1874093726615535616, 1874093726615535617, 9223372036854775806, 9007199254740992} {
		check(t, fmt.Sprintf("runs %d and %d", run, run+1), [][]byte{
			report(run, 212, ""), report(run+1, 80, `"TestLogin"`),
		}, Summary{2, 292, []string{"TestLogin"}})
		check(t, fmt.Sprintf("runs %d and %d, with the same result", run, run+1), [][]byte{
			report(run, 212, ""), report(run+1, 212, ""),
		}, Summary{2, 424, nil})
	}
}

func TestBadReport(t *testing.T) {
	for _, bad := range []string{`{"passed": 212, "failed": []}`, `{"run": null, "passed": 212}`, `<html>502</html>`, ``, `{"run": 1, "passed": 212} <html>`} {
		if got, err := Merge(report(4711, 80, ""), []byte(bad)); err == nil {
			t.Errorf("one of the reports is %q, and Merge returned %+v and no error", bad, got)
		}
	}
}
