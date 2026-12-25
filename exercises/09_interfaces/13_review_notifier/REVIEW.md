# Review: alerts by text message

A colleague asks for your review. The tests are green. The whole change is in
`change.diff`, with the line numbers of the new files.

> **Send alerts by text message too**
>
> The gardeners do not read their mail at night. With this change they also get a text
> message. The phone company takes 160 characters at most, so `All` asks each sender for
> its limit and cuts the alert.
>
> Each message costs 9 cents, and last summer a broken sensor sent 700 alerts in one
> night. So a `Phone` has a limit. When it is reached, that is no error: the mail goes
> out anyway. The program starts anew every evening, makes its senders once, and keeps
> them until the morning.

Comment on what you would want changed before this is merged. A good review finds the
problems and leaves the rest alone: some lines look odd and are fine, and some could be
nicer but are not worth your colleague's time. The runner counts what you find and also
your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes wrong for
whom, for example `store.go:12 two buyers can get the last ticket`. Then write yes under
the last heading.

## Your comments

## Next time

## Ready? Write yes below once your answers are final.
