Hints for this exercise, from far to near. Take one at a time.

## Compare how the two values travel through Load

TRIES takes effect and MAILS_PER_MINUTE does not, and no error is reported for
either. For each perMinute in Load, ask which line declared it.

## Count the declarations of perMinute

There are two variables called perMinute in Load. The one that is returned
and the one that receives the value read from MAILS_PER_MINUTE are not the same
variable, because an inner declaration hides the outer one.

## Assign to the outer variable

Read MAILS_PER_MINUTE into a variable that is visible when Load returns, or assign to
the existing one instead of declaring a new one in the if statement. Do the
error check and the MaxPerMinute check with that same variable.
