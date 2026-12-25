# Review: a level for juniors

A colleague asks for your review. The tests are green. The whole change is in
`change.diff`, with the line numbers of the new files.

> **Add a level for juniors**
>
> Members under 18 pay 400 cents from April on. A junior is less than a member and more
> than a guest, so that is where the new level stands. `LevelFor` finds the level when
> somebody joins, and the birthday is saved with the person. Who turns 18 gets the new
> level at the desk, by hand. We have no birthdays of the 900 people who are in the file
> already. All of them are over 18, and they keep their level.
>
> We also open a second hall. It has no file on the first morning, and `Load` no longer
> minds that.

Comment on what you would want changed before this is merged. A good review finds the
problems and leaves the rest alone: some lines look odd and are fine, and some could be
nicer but are not worth your colleague's time. The runner counts what you find and also
your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes wrong for
whom, for example `store.go:12 two buyers can get the last ticket`. Then write yes under
the last heading.

## Your comments

members.go:16 the file holds the numbers, so old members become juniors
members.go:56 any other error looks like an empty hall, and Save writes over it
members.go:46 leap days: people count as 18 some days before their birthday

## Next time

## Ready? Write yes below once your answers are final.
yes
