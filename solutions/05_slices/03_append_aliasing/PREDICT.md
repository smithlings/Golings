# Predict before you run

Read aliasing.go and aliasing_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## After both WithArg calls in the test, what does oneline hold?

[git log --stat]. base has spare capacity, so both appends write index 2
of the same array and the second overwrites the first.

## Does base itself change?

No. base still has length 2 and reads [git log]. Only the shared array
behind it changed, at an index base does not show.

## Ready? Write yes below once your answers are final.
yes
