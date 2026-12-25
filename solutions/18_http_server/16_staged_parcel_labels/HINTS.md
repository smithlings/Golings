Ask for one hint at a time. The first two are for stage 1, and the last two are for stage 2.

## Stage 1: what makes two orders the same?
The key was made up by a shop. It is unique among the keys of that shop at best. So what do you look
for, the key or more? A struct with two strings can be the key of a map, and it keeps the
two apart. If you glue two texts together, other pairs can give the same text.

## Stage 1: what do you keep?
A number is enough to answer a repeat. It is not enough to see that the key came back with
another parcel. Two values of type Parcel can be compared with ==. Many orders arrive at
once, so the map needs a lock, as in 12_goroutines/02.

## Stage 2: the time in between
The post needs three seconds. What does a repeat find in your map during that time? It has
to find something. Look in the map and leave a mark there in one step, under one lock, and
let the lock go before you call buy. Decide what a repeat does with a mark: answer 409, or
wait until the first order is done. A channel that gets closed wakes all who wait for it.
And if the shop of the first order hangs up in that time, what happens to the context that you
gave to buy? context.WithoutCancel makes one that goes on. It has no time limit, so give it one
with context.WithTimeout, or a post that never answers keeps the shop waiting for ever.

## Stage 2: when buy fails
Ask first whether the time was up. After buy, ctx.Err() says so, and errors.Is with
context.DeadlineExceeded does too. Then the label may be sold: the mark stays, and it has to say so,
because a repeat gets another answer than the one for a sale that still goes on.
After any other error the mark has to go away. The order that left it takes it away, and nobody
else does: by the time a repeat wakes up, the mark may belong to a newer order. And those who
waited must not all go to the post now. The simplest answer for them is the same failure,
because their shop will send the order again.
