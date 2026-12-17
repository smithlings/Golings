Hints for this exercise, from far to near. Take one at a time.

## Find the user that is turned away wrongly

The failing case is a user whose only fault, if any, is the age. Try the
boundary values around the limit and see which one is rejected.

## Check the age rule against its message

The message says "13 or more", so a user of exactly 13 is allowed. Read the
comparison in the age rule and ask whether 13 passes it.

## The operator is off by one

The rule rejects a user when `Age <= 13`, which includes 13. Change the
operator so that only ages below 13 are rejected.
