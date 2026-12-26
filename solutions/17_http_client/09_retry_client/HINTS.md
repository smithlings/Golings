Ask for one hint at a time. The first is for stage 1, the second for stage 2, the third for stage 3, and the last one is for stage 4.

## Stage 1: questions after every failed attempt
Is another attempt left? May this request arrive twice? Can another attempt end
differently? One "no" is enough to stop. When you give up, wrap the error of the last
attempt with %w, so that errors.AsType finds it. And each attempt needs a body that nobody
has read yet: clone the request in send and give it one from Request.GetBody, which is nil
for a request without a body.

## Stage 2: what the loop needs to know
Ask whether another attempt follows before the wait and not after it. The loop also needs to
hear from send how long the server asked it to wait. Try strconv on
Retry-After, and http.ParseTime if it is not a number. For a number that is too large,
strconv returns the largest int and an error that wraps strconv.ErrRange. A time.Duration
holds about 292 years, so limit what you read before you multiply it. Wait with a select
on a timer and the context, as in 13_channels/05_context_cancel.

## Stage 3: a different wait for each client
rand.N from math/rand/v2 gives a random duration below the one you pass. Its unit counts:
rand.N(1000) is less than a microsecond as a time.Duration. After a Retry-After the random
time comes on top, and without one it is the wait, with a limit that doubles.

## Stage 4: an answer that is too long looks complete
io.LimitReader ends at the limit as if the answer were over. Let it read one byte
more than MaxBody: if that byte comes, the answer was too long.
