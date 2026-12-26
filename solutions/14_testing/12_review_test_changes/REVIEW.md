# Review: make the tests stable

A colleague asks for your review. The tests are green. The whole change is in
`change.diff`, with the line numbers of the new files.

> **Make the tests stable**
>
> Since Monday, street and town have a line each in the letter, and the fee is in it. The
> letters go out, but two tests have been red since then, and nobody could release anything.
> This brings the tests up to date. In the code only a comment is new. One was too strict about its error.
> `TestOutbox` no longer has to close the outbox. There is also a helper, so that the tests are
> shorter, and one more fee.

Comment on what you would want changed before this is merged. A good review finds
the problems and leaves the rest alone: some lines look odd and are fine, and some
could be nicer but are not worth your colleague's time. The runner counts what you
find and also your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes
wrong for whom, for example `store.go:12 two buyers can get the last ticket`.
Then write yes under the last heading.

## Your comments

reminders_test.go:32 205 cents are 2.05 and not 2.5, the letter is wrong and the test now wants it so
reminders_test.go:44 any error will do now, and without ErrNoAddress nobody phones Ben
reminders_test.go:55 on a busy machine 50 ms are not enough, and Close is not tested any more

## Next time

## Ready? Write yes below once your answers are final.
yes
