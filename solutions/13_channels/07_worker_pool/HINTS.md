Hints for this exercise, from far to near. Take one at a time.

## Checksums never returns

The collector ranges over results, and workers range over jobs. Check
who should end each of those loops and whether anything does.

## Two channels, two closes

The producer closes jobs after its last send, which ends the workers.
Once wg.Wait returns, every worker is done sending, and only then is it
safe to close results, which ends the collector.

## Add one close to each goroutine

In the producer goroutine, close jobs when it finishes, using defer. In
the goroutine that already calls wg.Wait, close results right after it.
