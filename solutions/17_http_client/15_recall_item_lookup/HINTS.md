Hints for this exercise, from far to near. Take one at a time.

## Only the missing-item case misbehaves
Get seems fine. Run the test and compare what GetOrDefault does for a 404
with what it should do.

## Look at how the error is compared
Get wraps its sentinel errors with extra context. Ask whether a plain
comparison still recognises a wrapped error.

## Ask whether the chain contains it
Replace the equality check in GetOrDefault with a call that looks through
wrapped errors. The other branches can stay as they are.
