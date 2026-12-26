# Review: save the settings

A colleague asks for your review. The tests are green. The whole change is in
`change.diff`, with the line numbers of the new files.

> **Save settings from the admin page**
>
> The owner can now change the currency and the free shipping limit in the admin
> page, so this adds `Save`. Support also asked for the file name in the error
> from `Load`, because "no settings file" did not say which one. The setup page
> still opens by itself when the file is missing.

Comment on what you would want changed before this is merged. A good review finds
the problems and leaves the rest alone: some lines look odd and are fine, and some
could be nicer but are not worth your colleague's time. The runner counts what you
find and also your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes
wrong for whom, for example `store.go:12 two buyers can get the last ticket`.
Then write yes under the last heading.

## Your comments

settings.go:30 %v drops ErrMissing from the chain, so the setup page no longer opens for a missing file
settings.go:41 the error from Close is lost, so a full disk looks like a successful save
settings.go:44 0 means always free, but it is not written, and Load then falls back to 50.00

## Next time

## Ready? Write yes below once your answers are final.
yes
