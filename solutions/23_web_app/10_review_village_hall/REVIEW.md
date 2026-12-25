# Review: another day, and 40 more chairs

The website of a village hall shows who has booked which day. Everybody in the village
signs in before they get to this program, and each of them may change every booking,
because they all know each other. The forms are on a page that another program serves. A
colleague asks for your review. The tests are green, also with `-race`. The whole change
is in `change.diff`, with the line numbers of the new files.

> **Move a booking, and tell the caretaker what you need**
>
> Two things that people phone about. A booking can now be moved to another day, as long
> as the hall is free then. And under each booking you can leave messages for the
> caretaker, such as "40 more chairs, please". He does what each message says, so two
> people can add to the same booking. Line breaks are kept. A message may have 200
> characters, and what is longer is cut. After sending one you see the page with your
> message in it.

Comment on what you would want changed before this is merged. A good review finds
the problems and leaves the rest alone: some lines look odd and are fine, and some
could be nicer but are not worth your colleague's time. The runner counts what you
find and also your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes
wrong for whom, for example `store.go:12 two buyers can get the last ticket`.
Then write yes under the last heading.

## Your comments

hall.go:98 the day is checked and taken in two steps, so somebody who books it in between loses the booking
hall.go:121 this counts bytes and can cut an é in half
hall.go:134 a reload of this page sends the message again, and the caretaker brings 80 chairs

## Next time

## Ready? Write yes below once your answers are final.
yes
