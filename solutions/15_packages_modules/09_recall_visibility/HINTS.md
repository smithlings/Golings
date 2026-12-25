Hints for this exercise, from far to near. Take one at a time.

## Look at what an unrecognised or missing value turns into

The failing cases are the empty word, a misspelt word, and a Package that
was never filled in. They all end up importable by everyone.

## Follow the number they all become

A field nobody set holds the zero value of its type, and Parse returns
0 when it does not know the word. Check which named constant is equal to
that number.

## Make zero mean nothing

Change the constant block so that the first value is skipped and the
named constants start after it. Then the unset value matches none of the
cases and falls through to the closed result.
