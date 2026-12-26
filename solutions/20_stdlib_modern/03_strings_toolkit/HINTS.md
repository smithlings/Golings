Hints for this exercise, from far to near. Take one at a time.

## Try the awkward inputs
Words and ParseHeader work on tidy input. Feed them a double space, a tab, or
a value that contains a colon.

## Split cuts at every separator
Split gives an empty string between two neighbouring separators and cuts a
URL at its colon. There is a function that splits on whitespace runs, and one
that splits only once and tells you if it found the separator.

## Fields for words, Cut for the header
Use strings.Fields in Words. In ParseHeader use strings.Cut on the colon,
return false when it is not found, and trim both parts with strings.TrimSpace.
