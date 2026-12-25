# Review: walks with a rest

`track` is a public package. Walking clubs and a few websites import it, and nobody here
can see their code. The current version is 1.6.0. A colleague asks for your review. The
tests are green. The whole change is in `change.diff`, with the line numbers of the new
files.

> **Pauses, and a limit for uploads**
>
> People stop for lunch, and they want to see when and for how long. `Pauses` lists the
> rests, `Stats` counts them, and `Duration` is now the time that somebody really
> walked. The new `ReadWith` takes options. Websites let strangers upload recordings, so
> `MaxPoints` makes it stop with `ErrTooLong` before a huge one fills the memory. `Read`
> stays for everybody who needs no options. No exported name is removed or changed, and
> every program still compiles, so this can go out as 1.7.0.

Comment on what you would want changed before this is merged. A good review finds
the problems and leaves the rest alone: some lines look odd and are fine, and some
could be nicer but are not worth your colleague's time. The runner counts what you
find and also your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes
wrong for whom, for example `store.go:12 two buyers can get the last ticket`.
Then write yes under the last heading.

## Your comments

track.go:23 nothing ever reads MaxPoints, so a website that sets it still loads a huge upload
track.go:89 this hands out the slice inside the track, so a caller that sorts it changes it for everybody
track.go:99 clubs that use Duration for race results get other times after the upgrade, without any error

## Next time

## Ready? Write yes below once your answers are final.
yes
