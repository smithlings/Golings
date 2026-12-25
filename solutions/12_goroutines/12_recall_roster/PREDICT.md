# Predict before you run

Read roster.go and roster_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Slices that share an array, from 05_slices/04: handing out a slice does not
copy its elements.

## Where in the code?

The line return r.names in Names. The caller gets a slice of the roster's own
array, so sorting it reorders the roster. Return slices.Clone(r.names)
instead, while the lock is still held.

## Ready? Write yes below once your answers are final.
yes
