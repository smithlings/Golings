# Predict before you run

Read durations.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What does ParseTimeout("30") return? And ParseTimeout("1m30s")?

30ns and a nil error: time.Duration(30) is 30 nanoseconds, not seconds.
"1m30s" fails, because Atoi cannot read it.

## What does Backoff(3) return?

600ns. attempt*200 is a plain int, and converting it gives nanoseconds.

## Ready? Write yes below once your answers are final.
yes
