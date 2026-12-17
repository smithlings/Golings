// I AM NOT DONE

// Mixed: table-driven subtests, a helper, errors, strings and strconv.
//
// ParseRange reads a firewall port spec:
//
//	"443"        -> [443]
//	"8080-8082"  -> [8080 8081 8082]   (both ends included)
//	"9000-8000"  -> error: start after end
//	"80-70000"   -> error: ports are 1 to 65535
//	"http"       -> error: not a number
//
// This time the code has a bug too. Write the tests first, watch one fail,
// then fix ports.go.
//
// check_test.go runs your TestParseRange against three broken copies
// (ports_mutant*.go), and runs its own cases against the real ParseRange.
//
// TODO:
//  1. In ports_test.go, write TestParseRange as a table with t.Run
//     subtests, covering every line of the spec above. For the error
//     cases, a wantErr bool field in the table is enough. slices.Equal
//     compares the port lists.
//  2. Run it: one of your cases fails against the real code. Fix the bug
//     in ports.go.
//  3. Keep adding cases until every mutant is caught.
//
// Ask yourself: Which of the five example specs would your test fail first, and
// why?
package ports
