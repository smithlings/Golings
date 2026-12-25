# First move: one package every Monday

A message from Ida, who looks after the program of a music school:

> Every Monday I bring one package up to date, so that it never becomes a big job. Today
> it was the turn of pdf, which draws our invoices. I typed `go get example.org/pdf@v1.4.0`.
> The invoices look fine, but now a test is red that has nothing to do with drawing:
>
>     --- FAIL: TestReminder (0.00s)
>         reminder_test.go:15: invoice of 31 January, reminder on 3 March, want 28 February
>
> The reminders are sent as plain mail, and nobody has touched that code since the summer.
> On Friday all tests were green. Our `go.mod` has eleven packages, and pdf is the only
> one I have changed. Shall I just write 3 March into the test?

You can run any of these checks. They do not cost the same, and one check can
decide what the next one is worth.
Checks:

a. Read what is new in pdf 1.4.0. (15 minutes)
b. Take Friday's commit and run the test on it today. (2 minutes)
c. Compare `go.mod` with the one from Friday. (1 minute)
d. Type `go get example.org/pdf@v1.3.0` and run the test again. (1 minute)
e. Read the code of the reminders, and all of pdf. (a day)

Causes:

1. While the program runs, the new pdf changes something that the reminders also use.
2. The code of the reminders now runs with a newer version of another package.
3. The test depends on the day on which it runs.
4. The code of the reminders was always wrong, and until now no test has seen it.

Before each move, write what you expect to see. Then write the letter of one check,
and the runner shows what it returns. Take as many moves as you need, and name the
cause when you are sure.

## Move 1

Expect: one line is different, the one with pdf
Check: c

## Move 2

Expect: still red, if date is to blame and not pdf
Check: d

## Move 3

Expect:
Check:

## Move 4

Expect:
Check:

## Move 5

Expect:
Check:

## Cause

Cause: 2

## Next time
After an upgrade I read all of the diff of go.mod, not only the line I wanted.
