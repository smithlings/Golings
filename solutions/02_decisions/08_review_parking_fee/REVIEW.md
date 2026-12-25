# Review: evening price and discount cards

A colleague asks for your review. The tests are green. The whole change is in
`change.diff`, with the line numbers of the new files.

> **Evening price and discount cards**
>
> This goes live on 1 May. A car that comes at 18:00 or later then pays at most 300
> cents. We want the people who go to the theatre. The car park closes at midnight, and
> nobody is inside after that.
>
> The shops around us give discount cards to their customers. The card has a number on
> it, 10 for 10 per cent off, or 25, 33 or 50. Fractions of a cent are dropped, for
> whichever side.
>
> With three more rules the chain of ifs got long, so it is a switch now. The old prices
> are the same.

Comment on what you would want changed before this is merged. A good review finds the
problems and leaves the rest alone: some lines look odd and are fine, and some could be
nicer but are not worth your colleague's time. The runner counts what you find and also
your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes wrong for
whom, for example `store.go:12 two buyers can get the last ticket`. Then write yes under
the last heading.

## Your comments

fee.go:22 a short stay in the evening costs 300 now and not 200
fee.go:32 a new percent inside the if, so nobody gets the discount
fee.go:37 450/100 is 4, so half off 450 gives 250

## Next time

## Ready? Write yes below once your answers are final.
yes
