# Predict before you run

Read router.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What does Status("GET", "5") return, and why?

200, although 404 would be right. CutPrefix does not find /users/, so it
returns "5" unchanged. It also returns false to say so, but the code throws
that away. Atoi then reads 5, which is between 1 and 100.

## Which other request would get a status this code should not give?

Every path that is only a number from 1 to 100, such as "42". A path like
"/users/abc" gets the right 404, but only by luck. The error of Atoi is thrown
away too, and the 0 that is left happens to be outside 1 to 100.

## Ready? Write yes below once your answers are final.
yes
