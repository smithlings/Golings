Hints for this exercise, from far to near. Take one at a time.

## What is the same in all three types?

Created, Updated and the rule for setting them appear three times. Compare the
three Touch methods line by line. Which one breaks the rule?

## Embed, then delete

Write Timestamps on a line of its own inside each struct, with no field name.
Now the copied fields and the copied method can go. For one of the two types,
nothing of its Touch is left.

## Article still counts revisions

Keep a Touch on Article that does only the extra work, and call the inner method
for the rest. a.Touch(now) inside this method would call itself, for ever. Say
which one you mean: a.Timestamps.Touch(now).
