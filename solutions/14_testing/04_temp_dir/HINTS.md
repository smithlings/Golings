Hints for this exercise, from far to near. Take one at a time.

## MkdirTemp creates a directory nobody removes

Each run leaves another report-test directory in the temp dir. The test
has to arrange its own cleanup, or use something that does.

## Tests have their own temp directory

The testing.T value can hand out a fresh directory and removes it when
the test ends, so no error handling or cleanup code is needed.

## Replace the three lines that make the directory

Take the directory from the t method for temp directories. The rest of
the test, the write and the read back, stays the same.
