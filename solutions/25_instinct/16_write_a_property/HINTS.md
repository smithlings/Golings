Hints for this exercise, from far to near. Take one at a time.

## Begin with the promises

The header lists what Split promises. Each promise is a question about parts, text and
limit that you can answer without knowing the right result. Write one, run the tests, and see
which broken copies it already finds. The first comment in a broken copy says what is wrong.

## What gets past

If you compare only the number of bytes, a changed byte gets past. If you leave out all texts
that are not valid UTF-8, you never see what happens to them. Three of the promises
hold for them as well, and only the one about characters needs a condition. A limit below 4
is a case of its own: there are no parts to look at. With any other limit, an error is a mistake.

## When it fails on Split itself

Read the input in the message, and cut that text by hand with a pencil. Then compare with the
promise that failed. If the promise is in the header, FuzzSplit is right and Split is wrong. A
condition that makes FuzzSplit look away would only hide it.

## The mistake in Split

Split goes back from the cut to the place where a character begins. In valid UTF-8 that is at
most 3 bytes away. In a text with many bytes that begin no character, it goes on and on.
Where does the promise about the short parts tell it to stop?
