// I AM NOT DONE

// A customer says the March invoice was 1190.04 when they ordered and says
// 1190.03 now. A commit is one saved version of the project, and a tag is a
// name for one. HEAD is the version you have now. testdata/history.bundle
// holds the invoice tool's history: 40 commits, tag v1.0 printed the right
// total, and the last commit does not. A binary search over the commits finds
// the first bad one in about six builds, and git runs it for you given a
// command that exits 0 on a good commit, 1 on a bad one and 125 on one it
// cannot test (see the chapter README). Clone the bundle outside this repo
// first:
//
//	git clone exercises/26_tooling/07_find_regression/testdata/history.bundle /tmp/invoice
//
// In the clone, start with `git bisect start HEAD v1.0`. In the README's
// command, `sh -c` runs the text in quotes as a command line, `A || B` runs B
// only if A fails, and `grep -q WANT` prints nothing but succeeds if it finds
// WANT. ARGS is what the program needs to run, here the file march.csv.
//
// Done when: a file named ANSWER next to this one holds the subject line,
// and nothing else, of the first commit after v1.0 where `go run .
// march.csv` stops printing "total 1190.04".
package findregression
