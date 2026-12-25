Hints for this exercise, from far to near. Take one at a time.

## Be the writer yourself

Cover the text with a sheet of paper and move it to the right, a few letters at a time.
At which moments would you not dare to pass on what you see? What are you waiting for?

## Something has to last from one Write to the next

A Masker is a struct with a pointer receiver, so it can remember. Whose bytes are they,
and what does the caller do with them after your Write?

## Look at the end of the text only

Take the longest beginning of the key, without its last byte, and ask whether the text
ends with it. If not, try one byte less. bytes.HasSuffix answers that question.

## A lost piece, and the last one

What stands in the log just before a gap, and what comes just after it? You can remember that there
was a gap, and write something between the two that no key contains. At the end, only Close
knows that nothing more comes. What it sends can fail too, and the caller has to hear about it.
