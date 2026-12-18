# Predict before you run

Read switchcases.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which of GET, HEAD, OPTIONS and TRACE does IsSafeMethod report as safe as shipped?

Only TRACE. The other three cases match, run their empty bodies and leave
the switch, so the function falls to return false.

## Ready? Write yes below once your answers are final.
yes
