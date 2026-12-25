# Predict before you run

Read booking.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## One seat is left. Two calls of Book both read seats_left = 1, and neither gets a busy error. What is in the two tables when both have finished?

seats_left is 0 and there are two bookings. Both calls write 1 - 1, so the second write repeats the first, and nothing looks wrong in shows.

## Why does a mutex around tryBook not help here?

It guards one process only. The program runs on more than one server, and each has a mutex of its own, so two servers can still both read 1 seat left. What they share is the database, so the check has to happen there.

## A customer has already booked this show. How often does Book, as the code is now, send the INSERT for them?

Three times, with a pause each time. The UNIQUE constraint refuses it every time.

## Ready? Write yes below once your answers are final.

yes
