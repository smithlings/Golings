# Before you write code

This is a puzzle: the way to the answer is not given. Everything you need was in an
earlier chapter. Write your answer under each question and save. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with ours when you are done.

## The museum says no, and undoing the hotel fails too. What is true afterwards, and who has to know it?

The flight, the car and the museum are not booked. The hotel is, and the customer would pay for it.
The program cannot repair that, so a person has to, and the error is the only place where they can
read it. It must keep both: why the trip failed, and what is still open.

## The customer closes the page while the car is being booked. What do you still have to do, and what could stop you?

Undo the flight and the hotel, and the car as well if the company booked it. What could stop you is the
ctx of Book. It is over, and a request with such a ctx is never sent. So each Undo would fail at
once, exactly when it is needed.

An Undo needs a ctx that does not end with the customer, and still ends some time.

## Which parts of this can you solve already, and which exercises showed you how?

- Take things back in the opposite order: 04_functions/06, or a loop that runs backwards.
- Keep going after an error and report all of them: 10_errors/07.
- Clean up when the ctx is over, with a limit: 13_channels/11.
- Say which step it was: 10_errors/02.

What is left is small: to know which steps are booked. With a loop, these are the ones before the
present one.

## What is your first idea, and which case breaks it?

A defer step.Undo(ctx) after each Do. The order is right without any work. But it runs when all went well
too, its error is lost, and it uses the ctx that may be over. Each of these can be repaired, and
then it is a good solution: the defers look at the named result, and add to it.

## Ready? Write yes below once your answers are final.
yes
