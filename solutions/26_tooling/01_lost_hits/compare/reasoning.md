The word "one moment" decides it, and it is about locks, not speed.

{a} has one lock and one map. A snapshot takes the lock, copies the map and
lets go: a few lines, and it is one moment because nothing can write while
it copies.

{b} has eight locks so that requests for different paths do not wait for
each other. A snapshot cannot copy the shards one after another, because a
hit lands in a shard it has already copied and the copy mixes two moments.
It has to hold all eight locks at once, and always take them in the same
order, or two snapshots can wait for each other for ever. For as long as it
copies, every Hit waits, which is the one cost the shards were there to
avoid. The extra code buys nothing here, and the lock order is a new thing
to get wrong.

Nothing said the single lock was slow. Sharding is a fix for a cost that
a profile has shown, and nobody had run one.

{b} is the better start when that profile arrives. Say requests go up
tenfold, and go test -bench with -mutexprofile shows Hit spending most of
its time waiting for the lock: {a} then has to be taken apart, while {b}
only needs a larger shardCount. Ask whether the cost has been measured, and
which operation the next change needs to touch every part of.
