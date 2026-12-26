Hints for this exercise, from far to near. Take one at a time.

## Run the test and read the first failure

ParseRate does not return what the test expects, and it can crash the
caller. Think about which failures are bugs and which are just bad input.

## Bad input is not a bug

The panics in ParseRate turn ordinary bad input into a crash. The caller
cannot handle it. Meanwhile DefaultRate is calling a function whose
signature will change.

## Return errors, then add a Must wrapper

Make ParseRate return (int, error), with a descriptive error in each
place it panicked. Add MustParseRate that calls it and panics on error,
and use that one for DefaultRate.
