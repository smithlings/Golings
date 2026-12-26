# Predict before you run

Read Backoff in backoff.go, then write your answer under each question and save. The runner does
not run the tests until every question has an answer. It keeps your first answers,
so you can compare them with ours at the end.

## Backoff(100*time.Millisecond, time.Minute, 100) returns 100 delays. What are delay number 5, number 38 and number 60?

Number 5 is 1.6s, number 38 is -1306346h52m6s, and number 60 is 0s.

min(d, limit) keeps the result small, and that is why the loop looks right. But d itself goes
on doubling. A Duration is an int64 that counts nanoseconds, and an int64 ends at about 292 years.
From 100 milliseconds it takes 37 doublings to get there. Then the highest bit is on, which
is the sign, and min prefers a negative number to a minute. Each doubling moves the bits one
place to the left and puts a 0 on the right. After 56 of them nothing but zeros is left.

## A program waits for each of these delays before it asks the server again. What does the server notice?

At first nothing. The delays grow to a minute and stay there for half an hour. From number 38 on
most of them are negative, and time.Sleep returns at once for those. A few are a minute again, such
as 39, 45 and 47, because the highest bit happens to be off and min does its work. From number
57 on all delays are 0, and the program asks as fast as it can, without an end. That happens on
the one day on which the server is down for longer than half an hour, and every program that
uses Backoff does it.

A test with 10 attempts sees none of it. When a number grows with each round, ask what it
is after a thousand rounds, and limit the number itself, not only what you show of it.

## Ready? Write yes below once your answers are final.

yes
