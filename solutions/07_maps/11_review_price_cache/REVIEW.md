# Review: keep prices in memory

A colleague asks for your review. The tests are green. The whole change is in
`change.diff`, with the line numbers of the new files.

> **Keep prices in memory**
>
> A page with twenty products took twenty seconds, because we ask the supplier for
> each price. Now a `Desk` keeps what the supplier said. The site has one `Desk` for
> all customers and one for members. Both run for weeks, and customers can switch
> between euros and Swiss francs. When the supplier sends a new price list for some
> products, we call `Forget`. The status page shows how many prices we know. It also
> takes the list from `Known`, rounds it to whole euros and prints it.
>
> Only one request at a time uses a `Desk`, the caller sees to that.

Comment on what you would want changed before this is merged. A good review finds
the problems and leaves the rest alone: some lines look odd and are fine, and some
could be nicer but are not worth your colleague's time. The runner counts what you
find and also your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes
wrong for whom, for example `store.go:12 two buyers can get the last ticket`.
Then write yes under the last heading.

## Your comments

prices.go:32 the price in francs is kept under the same name as the price in euros, so a customer who switches gets the wrong one
prices.go:27 the Desk for members has no map, so the first price for a member panics
prices.go:49 the status page gets the real map and rounds the prices that customers pay

## Next time

## Ready? Write yes below once your answers are final.
yes
