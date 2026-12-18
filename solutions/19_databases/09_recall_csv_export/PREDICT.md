# Predict before you run

Read export.go and its test, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

The close error of something you write to being thrown away by a bare defer (10_errors, close errors).

## Where in the code?

defer w.Close() at the top of Export. The upload only sends its data on Close, so that is where a failure shows up, and the function returns without it.

## Ready? Write yes below once your answers are final.
yes
