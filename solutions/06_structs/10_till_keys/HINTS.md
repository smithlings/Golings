Hints for this exercise, from far to near. Take one at a time.

## Whose till?

Press gets the till at which somebody stands. Read the four functions in the list again. Which of
them do something with it?

## A method as a function

Press has the type func(till *Till). The example at the top shows how to write a method that already
exists as a function of that kind, without a literal. "coffee" needs a literal, because it knows a number.

## What does the display hold?

till.Total without brackets does not call Total, but it does take the receiver, at once. Look at
the receiver of Total: does it get the till or a copy of it? The keys do not have that problem,
because their methods have a pointer receiver.

## Two ways out

Ask for the total later, in a function that knows the pointer. Or let Total have the same kind of
receiver as the other methods of Till.
