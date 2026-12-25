Hints for this exercise, from far to near. Take one at a time.

## Say what each piece of the change is for

`git diff` shows the change in pieces. Each piece belongs to the repair, to -week, or
to nothing at all. The repair is one line in rota.go. The DEBUG line belongs to nothing,
so delete it from main.go in your editor first.

## A commit takes only what you put into it

`git add` chooses what goes into the next commit, and `git commit` makes it. rota.go has
a piece of both parts, so adding the whole file is too much for the first commit.
`git add -p rota.go` asks about each piece: `y` takes it, `n` leaves it. `git diff
--staged` shows what the next commit will have.

You can also do it without questions. Copy the file away, delete the function `week` from
rota.go in your editor, commit, and copy the file back.

## The commands, one after the other

In /tmp/dishes, after you deleted the DEBUG line:

    git add -p rota.go
    git commit -m "Let the rota begin with the first name"
    git add main.go rota.go
    git commit -m "Print a whole week with -week"

Answer `y` to the first question and `n` to the second one. Without questions, these
lines take the place of the first one:

    cp rota.go /tmp/rota-with-week.go

Now delete the function `week` and its comment from rota.go and save. Then:

    git add rota.go

After the first commit, get the function back with `cp /tmp/rota-with-week.go rota.go`.
At the end go back with `cd -` and hand in with the last command in doc.go.
