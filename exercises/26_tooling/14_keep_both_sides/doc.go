// I AM NOT DONE

// The minigolf place prints its prices with a small program. On Friday somebody made the
// commit "Round every price to whole euros". Now the till says 7.00, and the board at the
// gate says 6.50. The commit has to be taken back. But the others already have it, and two
// good commits came after it.
//
// So do not delete it: the copies of the others still have it, and the next merge would
// bring it back. Add a new commit instead that does the opposite. The README of this chapter explains the words, and what to do
// when git opens an editor. Start in the course's folder:
//
//	git clone exercises/26_tooling/14_keep_both_sides/testdata/history.bundle /tmp/minigolf
//	git -C /tmp/minigolf config user.name "Your Name"
//	git -C /tmp/minigolf config user.email you@example.com
//	cd /tmp/minigolf
//	git log --oneline
//
// `go run . 30 14` prints the price for somebody of 30 at 14:00. When it is right, go back
// to the course's folder with `cd -`, or in a new terminal cd there yourself, and hand in:
//
//	git -C /tmp/minigolf bundle create "$PWD/exercises/26_tooling/14_keep_both_sides/result.bundle" --all
//
// There are two stages. The second one is about a branch, and opens when this one passes.
//
// Done when: result.bundle next to this file holds your commits, and every old commit is
// still in the history. The last one builds and prints 6.50 for `go run . 30 14`. What the
// two good commits added still works: 1.00 less from 18:00 on, and 3.50 for everybody
// under 18.
package keepbothsides
