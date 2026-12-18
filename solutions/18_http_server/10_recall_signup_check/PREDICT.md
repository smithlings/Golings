# Predict before you run

Read signup.go and signup_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Reporting every problem at once (chapter 10, join errors). Validate returns at the first failure.

## Where in the code?

Validate. Each check returns immediately. Collect the errors in a slice and return errors.Join(errs...).

## Ready? Write yes below once your answers are final.
yes
