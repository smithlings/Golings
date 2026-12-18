# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until every question has an answer.
It keeps your first answers, so you can compare them with what the tests
show.

## Which idea from an earlier chapter do you think this is?

A variable shadowed by := in an if statement's init (chapter 02).

## Where in the code?

In Load, the if that reads WORKERS. workers, err := declares new variables that exist only inside the if, so the outer workers stays at DefaultWorkers. Assign to the outer one before the if instead.

## Ready? Write yes below once your answers are final.
yes
