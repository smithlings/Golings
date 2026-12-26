Hints for this exercise, from far to near. Take one at a time.

## Look at which errors For swallows

It treats every failure from load the same way. Look at the test's three
kinds of user.

## Only one failure has an obvious fix

A user with no saved settings can get a default. A database failure cannot
be fixed here, but the function reports it as success with a default.

## Branch on ErrNoSettings, wrap the rest

If errors.Is finds ErrNoSettings, return "light" and nil. For any other
error return an empty theme and the error wrapped as "theme for <user>:
<cause>" with %w.
