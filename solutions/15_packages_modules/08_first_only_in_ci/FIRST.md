# First move: it builds here

A message from Paul, who works on the booking site of a coach company:

> People can now ask for a seat with a view. I wrote it this morning, in a new file of
> the package booking, and one line of page.go calls it. Here everything is fine: `go
> build ./...` says nothing, and all tests are green. The build server says this,
> each time:
>
>     $ go build ./...
>     # example.org/coach/booking
>     booking/page.go:41:20: undefined: withView
>
> It has built this program every day for two years, and page.go is the only file it
> complains about. The function is there, I am looking at it! Everybody waits for this
> page, so I would like to do something that helps today. What do I do first?

You can run any of these checks. They do not cost the same, and one check can
decide what the next one is worth.
Checks:

a. Give the server the version of Go that Paul has. (half a day)
b. Ask Paul for `git status`, which lists the changes that are in no commit yet, and compare his last commit, the last state that he saved in git, with the one that the server has built. (1 minute)
c. Move the function into page.go and let the server build that. (10 minutes)
d. Empty the folder in which the go command on the server keeps finished packages, and build again. (20 minutes)
e. Let the go command on the server list the files of the package: `go list -f '{{.GoFiles}} {{.IgnoredGoFiles}}' ./booking`. (1 minute)

Causes:

1. The new file has never left Paul's computer.
2. The server has an older Go, which does not know something that Paul uses.
3. The server has the file, but it is not part of the package there.
4. The server builds with a finished package from before the change.

Before each move, write what you expect to see. Then write the letter of one check,
and the runner shows what it returns. Take as many moves as you need, and name the
cause when you are sure.

## Move 1

Expect: page.go and the new file side by side, if the server compiles both
Check: e

## Move 2

Expect:
Check:

## Move 3

Expect:
Check:

## Move 4

Expect:
Check:

## Move 5

Expect:
Check:

## Cause

Cause: 3

## Next time
When two computers disagree about the same commit, ask each of them what it is working with.
