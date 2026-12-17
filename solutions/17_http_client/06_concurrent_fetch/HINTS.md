Hints for this exercise, from far to near. Take one at a time.

## The test is about time, not results
The results may already be right. Look at how long the five calls take
together.

## Calls in a loop run one after another
Each check waits for the one before it, so the total is the sum of all calls.
Running them in goroutines lets them overlap, and each can write its own slot
of results.

## Start one goroutine per URL and wait
Use a sync.WaitGroup. Inside the loop, start each check with wg.Go and assign
to results[i], then call wg.Wait before returning. Take care that the closure
sees its own i and url.
