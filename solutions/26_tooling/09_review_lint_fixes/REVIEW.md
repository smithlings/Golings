# Review: no more warnings

A linter reads code and warns about habits that often go wrong. It does not know what the
program is for. A pottery studio has started to use one, and a colleague asks for your
review. The tests are green. The whole change is in `change.diff`, with the line numbers
of the new files.

> **Fix all warnings of the linter**
>
> From five warnings to none, so from now on we can see new ones at once. These were
> the five, in the order of the file:
>
> - this blank import has no comment that says why it is there
> - `!(a && b)` is easier to read without the brackets
> - the error of `w.Close` is not checked
> - an error is compared with `==`, use `errors.Is`
> - the error of `r.Close` is not checked
>
> Each fix is a single line, and nothing changes for our customers.

Comment on what you would want changed before this is merged. A good review finds
the problems and leaves the rest alone: some lines look odd and are fine, and some
could be nicer but are not worth your colleague's time. The runner counts what you
find and also your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes
wrong for whom, for example `store.go:12 two buyers can get the last ticket`.
Then write yes under the last heading.

## Your comments

studio.go:10 image/png is gone, so photos and screenshots in PNG are refused as an unknown format
studio.go:33 a pot that is paid but still at 200 degrees is handed out, and so is a cool one that nobody paid for
studio.go:54 if the last piece does not arrive, the names are lost and SaveNames says that all is well

## Next time
A warning is a question. Before I accept a fix, I ask what the answer was.

## Ready? Write yes below once your answers are final.
yes
