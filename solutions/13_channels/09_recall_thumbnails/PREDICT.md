# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until both have an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Handling an error twice. A failure should be logged or returned, not both.

## Where in the code?

In process, which logs the open failure and also returns it. Run then logs
the returned error again, so every failed job shows up twice.

## Ready? Write yes below once your answers are final.
yes
