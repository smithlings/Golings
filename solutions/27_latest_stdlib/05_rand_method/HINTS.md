Hints for this exercise, from far to near. Take one at a time.

## Look at where the random number comes from

Backoff is given a *rand.Rand, yet two generators with the same seed
disagree. Find which generator the numbers really come from.

## The top-level functions cannot be seeded

rand.N draws from the package's global generator, which the caller cannot
control. The Rand value passed in is not used at all.

## Call the method on r

Go 1.27 gives *rand.Rand an N method with the same shape as the top-level
function. Replace the package call with r.N and keep the arithmetic as it
is.
