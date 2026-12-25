# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until both have an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Sentinel errors, from 10_errors/03: a wrapped error is found with errors.Is,
not with ==.

## Where in the code?

The test err == ErrNotFound in GetOrDefault. Get returns ErrNotFound wrapped
in an error that also names the item. The two are different values, so the
test is never true and the fallback is never used. Write errors.Is(err,
ErrNotFound).

## Ready? Write yes below once your answers are final.
yes
