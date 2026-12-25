# Predict before you run

Read durations.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What does ParseTimeout("30") return? And ParseTimeout("1m30s")?

ParseTimeout("30") returns 30ns and no error. A Duration counts nanoseconds,
so time.Duration(30) is 30 of those and not 30 seconds. ParseTimeout("1m30s")
returns 0 and an error, because strconv.Atoi reads only whole numbers.
time.ParseDuration can read it.

## What does Backoff(3) return?

600ns. 3 * 200 is the plain number 600, and as a Duration that means 600
nanoseconds. The code never says that 200 are milliseconds. 200 *
time.Millisecond does.

## Ready? Write yes below once your answers are final.
yes
