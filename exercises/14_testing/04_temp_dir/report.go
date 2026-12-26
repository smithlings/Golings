// I AM NOT DONE

// Tests that touch the file system need their own directory, which no
// other test uses and which is removed when the test ends.
//
// The testing package can arrange that for you. For other things to undo
// (a server to stop, an env var to restore), register the undo yourself
// with t.Cleanup, which runs after the test and its subtests, last
// registered first:
//
//	srv := httptest.NewServer(handler)
//	t.Cleanup(srv.Close)
//
// check_test.go runs TestWrite with its own TMPDIR and fails if the test
// leaves anything behind in it, or here. It also runs TestWrite against broken copies
// of Write, which TestWrite must fail.
//
// TestWrite makes its directory with os.MkdirTemp and never removes it, so
// every run leaves another one in /tmp.
//
// Ask yourself: What would be left behind if this test wrote to the working
// directory instead?
//
// Done when: TestWrite in report_test.go still checks the file Write
// produces, passes, and leaves nothing behind, neither in the temp directory
// nor in the directory of this exercise.
package report

import (
	"os"
	"path/filepath"
	"strings"
)

// Write saves rows as dir/report.csv and returns the file's path.
func Write(dir string, rows []string) (string, error) {
	path := filepath.Join(dir, "report.csv")
	return path, os.WriteFile(path, []byte(strings.Join(rows, "\n")+"\n"), 0o644)
}
