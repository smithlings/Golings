Hints for this exercise, from far to near. Take one at a time.

## A race only shows when the test makes it happen

The test body is empty, and a single goroutine can never race with itself.
Think about what the detector needs to see before it can report anything.

## Several goroutines, one Store, at the same time

Start more than one goroutine that uses the same Store, and wait for them
all. Run the test with -race and with the racebug tag, which swaps in the
code that crashed.

## Make them touch and read at once

Use one NewStore, and in each goroutine call Touch, with some also calling
Get. Different ids work fine because the map itself is shared. Wait with a
WaitGroup before the test returns.
