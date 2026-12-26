Hints for this exercise, from far to near. Take one at a time.

## Read what Slugify promises and test each part

The one case now passes on every mutant. Each mutant breaks one promise
from the header: case, separators, or the ends. Run check_test to see
which mutants survive.

## A table keeps one loop for many cases

Make a slice of structs with a name, an input and the expected result,
then loop over it and call t.Run with the case name for each. The check
that TestSlugify has now goes inside, with the fields of tc in place of the
fixed texts.

## Add one case per promise

Cover mixed capitals, punctuation or several spaces between words,
leading and trailing junk, and digits. Add a case, run, and see which
mutant it catches until none survive.
