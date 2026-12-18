# Predict before you run

Read mirror.go and its test, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

A goroutine leak: senders blocked forever on a channel nobody reads any more (13_channels, goroutine leak).

## Where in the code?

The unbuffered replies channel in FirstReply. It returns after the first success, and the goroutines that answer later block on the send.

## Ready? Write yes below once your answers are final.
yes
