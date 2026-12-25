# Review: upload all photos at once

A colleague asks for your review. The tests are green. The whole change is in
`change.diff`, with the line numbers of the new files.

> **Upload all photos at once**
>
> An album has up to 24 photos, and sending them one after the other took a minute. Now
> they all start together, and it takes as long as the slowest one. The server is fine
> with 24 at a time, we asked.
>
> When a photo cannot be sent, the others still go on, and `Upload` returns one of the
> errors. The page then starts again with a new Album.
>
> While the upload runs, the page shows a bar. It asks `Sent` once a second.

Comment on what you would want changed before this is merged. A good review finds the
problems and leaves the rest alone: some lines look odd and are fine, and some could be
nicer but are not worth your colleague's time. The runner counts what you find and also
your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes wrong for
whom, for example `store.go:12 two buyers can get the last ticket`. Then write yes under
the last heading.

## Your comments

album.go:28 the lock is not given back, so all the other photos wait for ever
album.go:30 the links come in the order of finishing, and the page shows them like that
album.go:46 the page reads this during an upload, without the lock

## Next time

## Ready? Write yes below once your answers are final.
yes
