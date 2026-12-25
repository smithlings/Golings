# Predict before you run

Read photolog.go, then write your answer under each question and save. The runner does
not run the tests until every question has an answer. It keeps your first answers,
so you can compare them with ours at the end.

## Three photos take 2 seconds each. Which line does Copy write, as shipped, and when does it write it?

"0 photos in 0s", and it writes it at the end, after the third photo.

A line with defer does two things at two times. The call of writeLine waits until Copy returns. Its
argument does not wait: Go works it out at once, with all that is in it. So line(...) and
clock() run before the first photo, when copied is 0 and no time has passed. The text is
finished then, and only the writing comes later.

## A colleague writes: defer func(n int) { writeLine(line(n, clock().Sub(start))) }(copied). What is the line now?

"0 photos in 6s". The body of the function runs at the end, so clock() gives the right time. But
copied stands in the brackets at the very end, which makes it an argument, and that is taken
on the defer line, when it is 0.

So there are two forms, and you pick one by asking when a value is meant:

- defer f(x) uses x as it is now. That is right for defer file.Close() and for a lock that you
  release, because file will not change, or should not.
- defer func() { f(x) }() uses x as it is at the end. You need it for a count, a duration, or the
  error that a function returns.

## Why not put the line at the end of Copy, without defer?

Because Copy has more than one end. The return in the loop would need the same line again, and so
would each return that somebody adds next year. And when copyOne panics, no line of Copy
after that call runs, only what was deferred.

## Ready? Write yes below once your answers are final.

yes
