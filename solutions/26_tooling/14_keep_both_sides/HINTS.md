Hints for this exercise, from far to near. Take one at a time.

## Stage 1: find the commit, and leave it where it is

`git log --oneline` prints a line for each commit, newest first, with a short hash in
front. `git show` with that hash prints what the commit changed. The one to take back is
not the last one, so going back to an older state would lose the good ones too.

## Stage 1: let git write the opposite

    git revert --no-edit HASH

Put in the hash of "Round every price to whole euros". This makes a new commit that takes
back what that one did. Check it with `go run . 30 14`, then go back with `cd -` and hand
in with the last command in doc.go.

## Stage 2: read both sides of the conflict

After `git merge origin/students`, open price.go. Between `<<<<<<<` and `=======` is the
line of main, and between `=======` and `>>>>>>>` the line of the branch. Ask of each one
what it wanted to change: one raised the age, the other let students in. Neither line
does both.

## Stage 2: write the line, then finish the merge

Delete both lines and the three lines with the marks, and write one line instead:

    if v.age < 18 || v.student {

Then tell git that the file is ready, and finish:

    git add price.go
    git commit --no-edit

Go back with `cd -` and hand in with the last command in doc.go again.
