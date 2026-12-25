# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until both have an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Handling an error twice, from 10_errors/05: log an error or return it, but not
both.

## Where in the code?

In process. It logs that the file did not open, and it returns the same error
too. Run gets that error and logs it again, so every failed job is in the log
twice. Remove the log line in process.

## Ready? Write yes below once your answers are final.
yes
