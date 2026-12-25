Hints for this exercise, from far to near. Take one at a time.

## Take the four faults one at a time
Start with the double booking, because it changes tryBook. The other three are
in the loop in Book: which errors come round again, how often, and what the
pause listens to.

## The read is outside the transaction
seats_left is read before the transaction starts, and the UPDATE then writes a
number worked out from that read. Whatever another server did in between is
overwritten. The database has to check the seat at the moment it takes it.

## Let the statement do the check
An UPDATE can carry the condition in its WHERE clause and count down from the
value in the row. How many rows it changed tells you whether you got a seat.
Reading inside the transaction also works here, because SQLite in WAL mode then
answers 517 when the data has changed, and the whole transaction has to start again.

## Sort the error, then wait on two things
Take the *sqlite.Error out of err with errors.AsType, and look at the low 8 bits
of its code. Only a busy one goes round again, and nothing but ctx ends the loop.
When the UPDATE changed no row, find out whether the show exists at all.
For the pause, use the select on a timer and ctx.Done() from
13_channels/05_context_cancel.
