# Predict before you run

Read hooks.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What do the three hooks from ShutdownHooks([api worker cron]) say?

"stopping cron" all three times. They all capture current, which is
declared once outside the loop and holds the last service at the end.

## Does TestAddresses pass as shipped?

Yes. Since Go 1.22 each iteration has its own port, so &port is a
different address each time. Only ShutdownHooks is broken.

## Ready? Write yes below once your answers are final.
yes
