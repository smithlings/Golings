Hints for this exercise, from far to near. Take one at a time.

## Work through the failure cases in order

Load is a stub. Deal with reading the file first, then decoding, then
checking values, one at a time against the tests.

## Decide for each failure: handle or return

A missing file is expected, so handle it with errors.Is on the not-exist
error and return Default. Other read errors and bad JSON go back wrapped
with the path.

## Decode into a copy, then validate

Copy Default and decode into the copy, so absent keys keep their
defaults. Then check each rule, collect an error wrapping ErrInvalid per
failure and join them. If there are none, return the Config and nil. Otherwise wrap the
result like the others: wrapping a nil error would make a real one.
