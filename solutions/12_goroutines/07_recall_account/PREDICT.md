# Predict before you run

Read account.go and account_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

defer for cleanup (chapter 04). An early return skips the cleanup at the
end of the function.

## Where in the code?

Withdraw. The ErrInsufficient return happens before the Unlock, so the
mutex stays locked. Defer the Unlock right after the Lock.

## Ready? Write yes below once your answers are final.
yes
