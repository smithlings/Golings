// I AM NOT DONE

// A customer says the March invoice was 1190.04 when they ordered and says
// 1190.03 now. testdata/history.bundle holds the invoice tool's history: 40
// commits, tag v1.0 printed the right total, and the last commit does not.
// A binary search over the commits finds the first bad one in about six
// builds, and git runs it for you given a command that exits 0 on a good
// commit, 1 on a bad one and 125 on one it cannot test (see the chapter
// README). Clone the bundle outside this repo first:
//
//	git clone exercises/26_tooling/07_find_regression/testdata/history.bundle /tmp/invoice
//
// TODO:
//  1. Find the first commit after v1.0 where `go run . march.csv` stops
//     printing "total 1190.04".
//  2. Write its subject line, and nothing else, in a file named ANSWER next
//     to this one.
package findregression
