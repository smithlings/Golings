Hints for this exercise, from far to near. Take one at a time.

## Run the test with -race and treat the report as a clue

It names where memory was touched, not where it began to be shared. Follow
that memory back to the point where it passes from the goroutine that
updates it to the one that reads it.

## Find the hand-over between the parts

The monitor loop updates the aggregator while another goroutine renders. The
only thing handed across is a Snapshot, so ask what it really contains and
who else holds the same data.

## Make the receiver own what it is given

Look at how Snapshot builds its copy, and how deep that copy goes. A lock
added at the lines the report names would only move the race, and the next
round must still start while the last report is written.
