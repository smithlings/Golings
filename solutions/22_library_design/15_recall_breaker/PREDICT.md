# Predict before you run

Read breaker.go and its test, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Value and pointer receivers, from 06_structs/03: a method with a value
receiver works on a copy.

## Where in the code?

The receiver (b Breaker) of Record. It adds 1 to failed in a copy, and the
copy is gone when Record returns. The breaker that New returned still has 0
failures and never opens. Use (b *Breaker) for Record, and for Allow as well.

## Ready? Write yes below once your answers are final.
yes
