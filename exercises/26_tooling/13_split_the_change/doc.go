// I AM NOT DONE

// You washed up on day 1 although it was Ana's turn, so you repaired the rota of your
// flat. On the way you also added -week, and now all of it lies in one change. The others
// want the repair today, and talk about -week on Sunday. For that, the repair has to be
// a commit of its own. The DEBUG line belongs in no commit. Delete it in your editor first.
//
// A commit is one saved step of a project, with a line that says what it does. The README
// of this chapter explains the words and commands of git. Start in the course's folder:
//
//	git clone exercises/26_tooling/13_split_the_change/testdata/history.bundle /tmp/dishes
//	git -C /tmp/dishes config user.name "Your Name"
//	git -C /tmp/dishes config user.email you@example.com
//	git -C /tmp/dishes apply "$PWD/exercises/26_tooling/13_split_the_change/testdata/change.diff"
//	cd /tmp/dishes
//	git diff
//
// The files now hold the whole change, and nothing of it is in a commit. Both parts are
// in rota.go. Make your commits there. Then go back to the course's folder with `cd -`,
// or in a new terminal cd there yourself, and hand them in:
//
//	git -C /tmp/dishes bundle create "$PWD/exercises/26_tooling/13_split_the_change/result.bundle" --all
//
// Done when: result.bundle next to this file holds the old commits and yours.
//
//   - One commit has the repair (`go run . 1` prints Ana) and nothing of -week, neither
//     in main.go nor in rota.go.
//   - The last commit has both. `go run . -week 1` prints the names of seven days.
//   - Every new commit builds, and none has the DEBUG line.
//   - No two commits have the same first line, the old ones included. Nobody checks how
//     good yours are.
package splitthechange
