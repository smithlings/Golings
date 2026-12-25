# Predict before you run

Read export.go and its test, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

The error of Close, from 10_errors/09: when you write to something, Close can
fail, and that error matters.

## Where in the code?

The line defer w.Close() at the top of Export. The upload sends its data only
when it is closed, so this is where a failure shows. A plain defer throws the
error away, and Export returns nil. Use a named result and join the error of
Close to it.

## Ready? Write yes below once your answers are final.
yes
