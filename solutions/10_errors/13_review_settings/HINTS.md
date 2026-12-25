Ask for one hint at a time. They say how to read, not what is wrong.

## Read the promises before the code
The description says what still has to work after this change, and so do the
comments on the exported names. Write each promise down and look for the line that
keeps it.

## Follow one value all the way round
Take a value the owner could choose, save it by hand, then load it again. Do the
same with the smallest and the emptiest value the comments allow.

## Ask of every error who hears about it
For each call that can fail, follow the error to the person who needs to know. Is
it still the same error when it gets there? And could this call fail at all?
