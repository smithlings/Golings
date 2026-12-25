# Predict

Read renewals.go, and answer before you run anything. A wrong guess is fine. Comparing it
with what happens is the lesson. 2026 is not a leap year.

## start is 31 January 2026. Which day does the code return first?

3 March 2026.

AddDate(0, 1, 0) adds one to the month and gets 31 February. No such day exists, so it
counts on: 28 February is the last real one, and three days later it is 3 March. time.Date
does the same with 31 February. Neither gives an error, and February has no payment.

## The code goes on from there. Which day is payment number 12?

3 February 2027, and not 31 January.

Every step begins at the day before it. After the first step the 31 is lost, and all that
follow fall on the 3rd. One short month has moved the subscription for good.

## Somebody repairs it: each time he adds i months to start, not one month to the last day. Which are the first three days now?

3 March, 31 March and 1 May.

Now one short month does not harm the next ones, and that half of the repair is right. But
March has two payments, and February and April have none. Adding 30 days each time is no
better: a year has 365 days, not 360.

What is missing is a decision that no package can take for you: what does "every month"
mean for the 31st? Here it is the last day of a short month. A bank or a landlord may
have decided otherwise.

## Ready? Write yes below once your answers are final.
yes
