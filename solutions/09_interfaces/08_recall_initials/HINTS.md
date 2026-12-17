Hints for this exercise, from far to near. Take one at a time.

## Compare the failing badges with the names that pass

Look at which names break and what they have in common. The plain ASCII
names are fine.

## Something in the loop is not stepping through letters

Look at what the index and the s.Name[i] expression give you, and what
string() makes of it. Not every character is one byte long.

## Walk the name in whole characters

Loop in a way that gives you each character, and track the one before
it to tell when a new word starts. Start as if a space came before the
first character.
