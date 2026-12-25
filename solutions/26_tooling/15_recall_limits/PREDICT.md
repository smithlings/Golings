# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until every question has an answer.
It keeps your first answers, so you can compare them with what the tests
show.

## Which idea from an earlier chapter do you think this is?

A variable that lives only inside an if, from 02_decisions/01.

## Where in the code?

The line if perMinute, err := intFrom(env, "MAILS_PER_MINUTE", ...) in Load. The :=
makes a new perMinute for this if only. It is checked and then lost, and the outer
perMinute is still DefaultPerMinute at the return. Read the value before the if,
so that there is only one perMinute.

## Ready? Write yes below once your answers are final.
yes
