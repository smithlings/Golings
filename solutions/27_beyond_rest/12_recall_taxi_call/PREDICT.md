# Predict before you run

Read office.go, taxi.proto and the test, then write your answer under each question and
save. The runner does not run the tests until every question has an answer.
It keeps your first answers, so you can compare them with what the tests
show.

## Which idea from an earlier chapter do you think this is?

A number without a unit that becomes a time.Duration, from 20_stdlib_modern/02.

## Where in the code?

The line wait = time.Duration(s) in Call. s is a number of seconds, and a Duration
counts nanoseconds, so 5 seconds become 5 nanoseconds. The time is over before a taxi can
get free. It has to be time.Duration(s) * time.Second.

## Ready? Write yes below once your answers are final.
yes
