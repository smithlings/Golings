Hints for this exercise, from far to near. Take one at a time.

## Only the valid configs fail

The test reports a non-nil error for configs that have no problems, while
the messages for bad ones are right. Look at what Check hands back when it
found nothing.

## Print the value Check returned

The test message prints the error with %#v. Compare what it shows with a
plain nil, and ask what exactly sits inside the error value when no problem
was added.

## Return a bare nil when there is nothing to report

Do not rely on the variable that happens to be empty. Before the last line,
test for the no-problems case and return nil directly, so that the caller's
comparison with nil is true.
