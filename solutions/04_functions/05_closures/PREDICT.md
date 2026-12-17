# Predict before you run

Read ids.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## If you move `next := 0` out of the literal into NewIDGenerator, does orders() in the test return "ord-1" or "ord-4"?

"ord-1". Each call to NewIDGenerator declares a new next, so every
generator has its own counter. The literals only share a variable when
they come from the same call.
