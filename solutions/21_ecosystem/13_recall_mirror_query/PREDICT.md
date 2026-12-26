# Predict before you run

Read mirror.go and its test, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

A goroutine leak, from 13_channels/06: a goroutine waits forever to send,
because nobody receives any more.

## Where in the code?

The line replies := make(chan reply) in FirstReply. The function returns after
the first good reply and stops receiving. The goroutines of the other mirrors
then wait at replies <- forever. Give the channel room for all of them:
make(chan reply, len(mirrors)).

## Ready? Write yes below once your answers are final.
yes
