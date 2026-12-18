# Predict before you run

Read the ticket in relay.go and the code, then write your answer under each
question and save. The runner does not run the tests until every question
has an answer. It keeps your first answers, so you can compare them with
what the tests show.

## What do you think is wrong, and which earlier chapters does it come from?

Two things. Publish returns at the first failure, so the other goroutines
block forever sending on an unbuffered channel nobody reads (chapter 13),
and the report names only that first failure. And deliver builds its
request without ctx, so a subscriber that never answers holds its goroutine
open even after the caller gave up (chapter 17).

## Where in the code?

The loop that reads results in Publish, the make of the results channel,
and http.NewRequest in deliver.

## Ready? Write yes below once your answers are final.
yes
