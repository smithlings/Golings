//go:build stage2

// Stage 2: bring in the branch.
//
// While you were busy, a colleague worked on a branch called students. Go back to
// your clone with `cd /tmp/minigolf`, look at the branch, and merge it:
//
//	git log --oneline origin/students
//	git merge origin/students
//
// Git stops with a conflict: main and the branch changed the same line, each for a
// reason of its own. The README shows how to read what git wrote into the file. Now it is
// you who decides what that line says. Then hand in again.
//
// Done when: the commits of the branch are in the history, everybody under 18 still
// pays 3.50, and so do students of any age, as in `go run . 30 14 student`.
package keepbothsides

import "testing"

func TestMerged(t *testing.T) {
	h := openResult(t)
	if missing := h.commits("refs/course/students", "--not", h.tip); len(missing) > 0 {
		t.Fatalf("the commit %v of the branch students is not in the history of your last commit, %v. Did you commit the merge, and hand in again after it?", missing[0], h.commits("-1", h.tip)[0])
	}
	checkPrices(t, h, []visit{
		{"17 14", "3.50", "everybody under 18 pays the small price, says main"},
		{"30 14 student", "3.50", "students pay the small price, says the branch"},
		{"17 14 student", "3.50", "both reasons hold"},
		{"30 19 student", "2.50", "it is 1.00 less from 18:00 on"},
		{"30 14", "6.50", "no reason for the small price holds"},
	})
}
