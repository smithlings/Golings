Hints for this exercise, from far to near. Take one at a time.

## Stage 1: one after the other

Which loop ends by itself when a channel is closed? 13_channels/02 has it. show is an
ordinary call, so your code goes on when it has returned.

## Stage 2: who waits for whom?

Draw the sender, Run and the display as three people. Write down who may wait and who
may not. A goroutine can only wait in one place at a time. Where does yours
stand while show is busy?

## Stage 2: offer something only when there is something

A select can receive a new price and hand out an old one, whichever comes first. But when
nothing waits, there is nothing to hand out. A channel variable that is nil is never
ready, so its case is left out. Which variable could be nil, and when? The same trick
works for in once it is closed.

It also works without nil. Ask first whether something waits. If nothing does, a plain receive is
enough, and only otherwise you need the select with both cases.

## Stage 3: what does a second display share with the first?

Each display has its own newest prices and its own queue, because each is at another
place. What do they have in common? Is there anything in your Run that could run twice?
