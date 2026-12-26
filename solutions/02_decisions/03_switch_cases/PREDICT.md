# Predict before you run

Read switchcases.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which of GET, HEAD, OPTIONS and TRACE does IsSafeMethod report as safe as shipped?

Only TRACE. A case in Go does not run on into the next one. GET, HEAD and
OPTIONS match a case with nothing in it, so the switch ends there and the
function goes on to return false.

## Ready? Write yes below once your answers are final.
yes
