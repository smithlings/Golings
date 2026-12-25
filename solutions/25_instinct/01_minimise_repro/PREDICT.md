# Predict before you cut

Read export.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with where the bug turned out
to be.

## Which function do you think holds the bug, and why?

The bug is in batch. It empties current with current[:0], which keeps the same
array, so all batches share one array and show the last IDs written to it. It
is a good first guess, because the batches are what is wrong. dedupe also
reuses an array, but there it does no harm.

## What will you delete first, and what do you expect to happen?

Parsing and validation are a good first cut: give the lines straight to batch.
They only decide which IDs come in, so the bug should still be there without
them. If it had gone, that would have told you something too. Then you undo
the cut and try another one.

## Ready? Write yes below once your answers are final.
yes
