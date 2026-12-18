# Predict before you run

Read money.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## As shipped, does the Sum([]int{1, 2, 3}) check in the test run and pass?

No. The package does not compile, so no test runs at all, not even the
int one.

## After your fix, would Sum([]time.Duration{...}) compile?

Yes. time.Duration is defined as int64, so ~int64 accepts it.

## Ready? Write yes below once your answers are final.
yes
