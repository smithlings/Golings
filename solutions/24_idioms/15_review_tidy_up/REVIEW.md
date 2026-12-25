# Review: only tidied up

Each night a program adds up the water that every house in a town has used. The folder it
reads has one file for each of the 4,000 houses. A colleague asks for your review. The
tests are green. The whole change is in `change.diff`, with the line numbers of the new
files.

An `fs.FS` is a folder to read from. `os.DirFS` makes one from a folder on the disk.

> **Tidy up meters, no change in behaviour**
>
> `readHouse` was nested five deep, and hard to follow. Now each function has one job,
> bad lines are sorted out first, and the good case stays at the left margin. I also
> added a test for bad lines, because there was none. It only moves code around, so this
> should be a quick one.

Comment on what you would want changed before this is merged. A good review finds
the problems and leaves the rest alone: some lines look odd and are fine, and some
could be nicer but are not worth your colleague's time. The runner counts what you
find and also your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes
wrong for whom, for example `store.go:12 two buyers can get the last ticket`.
Then write yes under the last heading.

## Your comments

meters.go:42 the files are closed only when Report returns, so 4,000 files are open at once, and a server with a lower limit makes no report
meters.go:77 9999 was allowed and is now refused, so one burst pipe stops the report for the whole town
meters.go:60 the number of the line is gone from the error, and the office cannot find the line to correct

## Next time

## Ready? Write yes below once your answers are final.
yes
