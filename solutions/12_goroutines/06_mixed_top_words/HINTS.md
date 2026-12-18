Hints for this exercise, from far to near. Take one at a time.

## Split the work into the slow part and the fast part

Loading a document waits on the network, so those calls should overlap.
Counting and sorting only compute and can happen after.

## Many goroutines share one count map

Run every loader in its own goroutine and wait for all of them. Either
guard one shared map with a mutex, or give each goroutine its own map and
merge afterwards. Do the slow load outside the lock.

## Then sort a slice built from the map

Lowercase each word as you count it. Build a WordCount slice from the
map, sort with slices.SortFunc by count descending, with ties broken by word
(cmp.Or chains the two comparisons), and cut it to n,
taking care when n is larger than the number of words.
