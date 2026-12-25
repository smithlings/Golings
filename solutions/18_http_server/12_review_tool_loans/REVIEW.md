# Review: renew a loan online

A colleague asks for your review. The tests are green, also with `-race`. The whole
change is in `change.diff`, with the line numbers of the new files.

> **Members can renew their loans on the website**
>
> People ring the counter all day to keep a tool a little longer. The website gets a
> list of what a member has at home, with the tool that is due first at the top, and
> a renew button next to each. The button gives them two weeks from the moment they
> press it. Most of them do this on their phones, in the garden, where the connection
> is bad. We also show how often a loan was renewed. The website calls it "due date"
> everywhere, so the JSON does that now too.

Comment on what you would want changed before this is merged. A good review finds
the problems and leaves the rest alone: some lines look odd and are fine, and some
could be nicer but are not worth your colleague's time. The runner counts what you
find and also your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes
wrong for whom, for example `store.go:12 two buyers can get the last ticket`.
Then write yes under the last heading.

## Your comments

loans.go:23 the receipt printer looks for "due" and will print receipts without a date
loans.go:77 adds two weeks to the old date, so a second tap on a bad connection gives four weeks
loans.go:97 the list keeps pointers to the desk's loans and reads them after the lock is gone

## Next time

## Ready? Write yes below once your answers are final.
yes
