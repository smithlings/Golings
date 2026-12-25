# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until every question has an answer.
It keeps your first answers, so you can compare them with what the tests
show.

## Which idea from an earlier chapter do you think this is?

A nil pointer in an interface, from 09_interfaces/06: the interface itself is
then not nil.

## Where in the code?

The line return probs at the end of Check. For a good config probs is a nil
*Problems. Returned as an error it still carries that type, so err != nil is
true and the service does not start. Return nil itself when there are no
problems.

## Ready? Write yes below once your answers are final.
yes
