# Predict before you run

Read health.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## The database is away for two minutes. What does the manager do with the eight copies, and why are the tides gone for twenty?

All eight answer no to both questions, so the manager stops all eight and starts new ones. A new start does
not bring the database back. The new copies read the large table first, which takes up to two minutes, and in that time they
answer no to /livez as well. So they are stopped again before they are ready. It goes on like this
until somebody steps in. With two answers, the copies would have waited for two minutes and gone on.

## The worker gets stuck. Which of the two answers has to be no, and does it help?

The one of /livez. Nothing outside is broken, and the copy does not come out of this by itself, so a new start does help. That is the
test for each reason: a new start has to make it better. If it does not, the reason belongs to /readyz, or to neither.

## Ready? Write yes below once your answers are final.

yes
