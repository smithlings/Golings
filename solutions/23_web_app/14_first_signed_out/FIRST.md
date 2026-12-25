# First move: please sign in again

A message from the office of a language school:

> Since Tuesday of last week, pupils write to us that they are suddenly signed out.
> They click on the next lesson and get the sign-in page. They sign in and go on, and
> later it happens again. It can hit anybody, but most of them write in the evening.
> We never had this before, and the last release of the program was a month ago. As
> far as I know, it gives each browser a cookie with a session ID, and has a table in
> memory that says who the ID belongs to. Could you find out what is wrong?

You can run any of these checks. They do not cost the same, and one check can
decide what the next one is worth.

Checks:

a. Follow one pupil who complained through the logs, request by request. (10 minutes)
b. Let sessions live for a whole day without use, and count the complaints. (a day)
c. Ask the people who look after the program what they changed on that Tuesday. (2 minutes)
d. Replace the code for cookies and sessions with a well-known library. (a week)
e. Draw a graph of the sign-ins per hour, for the last three weeks. (30 minutes)

Causes:

1. A session ends too early when a pupil has not clicked for a while.
2. The program crashes now and then. It starts again with an empty table.
3. Two copies of the program answer the pupils, and each has a table of its own.
4. The browser leaves the cookie out of some requests.

Before each move, write what you expect to see. Then write the letter of one check,
and the runner shows what it returns. Take as many moves as you need, and name the
cause when you are sure.

## Move 1

Expect: a long pause before the sign-in page if the session ended, and no session ID if the browser left it out
Check: a

## Move 2

Expect:
Check:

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

Cause: 3

## Next time
