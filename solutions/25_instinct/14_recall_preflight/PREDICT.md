# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until every question has an answer.
It keeps your first answers, so you can compare them with what the tests
show.

## Which idea from an earlier chapter do you think this is?

A nil pointer stored in an interface is not a nil interface (chapter 09).

## Where in the code?

The final return of Check. probs is a nil *Problems when nothing went wrong, and returning it as an error makes a non-nil interface holding a nil pointer. Return a literal nil when there are no problems.

## Ready? Write yes below once your answers are final.
yes
