# Predict before you run

Read hooks.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What do the three hooks from ShutdownHooks([api worker cron]) say?

All three say "stopping cron". The variable current is declared once, before
the loop, and all three functions use that same variable. They read it only
when they are called. By then the loop is over and current holds the last
service.

## Does Addresses return pointers to 80 and 443 as shipped?

Yes. Since Go 1.22, port is a new variable in each round of the loop, so every
&port is a different address. That does not help ShutdownHooks, because its
variable current is declared outside the loop.

## Ready? Write yes below once your answers are final.
yes
