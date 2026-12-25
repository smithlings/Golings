# Predict before you run

Read slip.go, then write your answer under each question and save. The runner does
not run the tests until every question has an answer. It keeps your first answers,
so you can compare them with ours at the end.

For the second question, here are four things a program needs to name. The top of
slip.go shows the forms. Guess where you are not sure.

    a. the number of days in a week
    b. a text that you will put together line by line
    c. a byte counter that starts at 512 and goes to a function that takes an int64
    d. the number of guests, which you have just counted

## After Slip("hinges", "4", "350"), what does Slip("lamps", "2", "900") return as shipped?

Both orders: the three lines for the hinges, then the three lines for the lamps.
text stands outside the function, so there is only one, and += adds to what the
first call left there. pieces does no harm, because each call gives it a new value
before reading it. It should still move inside: outside, the next order can see it,
and one forgotten line is enough to print it.

## Which form would you use for a to d?

| What you want to say                 | Form                  |
| ------------------------------------ | --------------------- |
| a. never changes                     | const daysPerWeek = 7 |
| b. starts empty                      | var text string       |
| c. has a value, but the type matters | var count int64 = 512 |
| d. has this value now                | guests := 12          |

For c, count := int64(512) says the same and is just as good. count := 512 is not: it
makes an int.

When you hesitate between two forms, ask what the reader should know: "it starts empty",
"it has this value" or "it never changes". The README of chapter 01 has the forms for
several names at once.

## Ready? Write yes below once your answers are final.
yes
