Both can do it, and each pays for one half of the change.

{a} may change its map. So Set is one line under the lock that is there already. But the page cannot
read a map that others change, and it cannot hold the lock for a minute either, because Set would
wait, and behind a waiting Set every Convert too. So All makes a copy each time. With 170 rates
that is 6.6 KB, 500 times a second.

{b} never changes a map that it has stored. So All hands out the map as it is, and copies nothing.
Set pays instead: it copies the map, changes the copy and stores that, 6.6 KB again, but only a few
times a minute. And Load, change, Store are three steps now. Without the new mutex two clerks can
take the same map, and the second Store throws the first correction away. A whole new list can get lost
in the same way, so Replace needs the mutex too. That is easy to forget, and it goes wrong
about once a year.

Here many read everything and few change something, so {b} has the better numbers. 3 MB of copies a
second would not hurt a server either. If you took {a} because its lock is easier to get right, that is a
good reason as well.

Under another change {a} wins clearly. Say the office also deals in 200,000 shares, and 3,000 prices
a second change one by one. {b} would copy 7 MB for each of them. {a} changes one entry.

Did you see a cheaper {a}? Replace stores a new map there too. So as long as there is no Set, All could
take the map under the lock, let go, and read on without a copy. It is Set that ends this, because it
changes the map that somebody may be reading.
