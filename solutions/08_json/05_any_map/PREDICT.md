# Predict before you run

Read flags.go, then write your answer under each question and save. The runner does
not run the tests until every question has an answer. It keeps your first answers,
so you can compare them with ours at the end.

## What does RetryLimit return for {"retries": 3} as shipped, and why?

0 and the error "retries: want int64, got float64". JSON has one kind of number, with
or without a fraction, so encoding/json makes each one a float64, even 3. It never
looks at the digits to pick an int.

## Suppose number asks for the type that the value really has, and then converts it to int64. What does AccountID return for {"account_id": 9007199254740993}?

9007199254740992, and no error. The last digit is 2 and not 3, so this is somebody
else's account. A float64 keeps 53 bits of digits. Above 9007199254740992 it can
hold only every second whole number. This one lies exactly between two of them, and
is rounded to the one below. By the time your code
sees the value, the last digit is already gone.

For retries this repair is good enough. For account numbers it passes every test with
small numbers and fails on the day the numbers get large.

## Ready? Write yes below once your answers are final.

yes
