Hints for this exercise, from far to near. Take one at a time.

## Do Index first

Summary depends on its result, so get Index right before the rest. Both
functions are stubs.

## Line numbers start at 1 and each line counts once per word

Range over the lines with their position, split each with strings.Fields,
and lowercase each word. A word repeating on one line must not add its
number twice; lines are visited in order, so look at the last number stored.

## Summary walks the sorted words

Loop over the words in sorted order, turn each line number into text,
join them with commas, and write one "word: numbers" line per word. Keep
the trailing newline after each line.
