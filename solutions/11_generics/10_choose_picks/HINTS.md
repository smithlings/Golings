Hints for this exercise, from far to near. Take one at a time.

## Compare the three winners on a tie

Run the tests and see which of the three functions picks a different item
than the other two when two offers are equally good.

## What decides whether a later item replaces the winner

A later item should replace the current winner only when it is clearly
better than the winner. Read the operator each function uses for that.

## One comparison lets an equal item through

The test for a flight uses a comparison that is also true when the two
minutes are equal, so the later flight takes over. Rooms and trains use one
that is only true when the new item is better.
