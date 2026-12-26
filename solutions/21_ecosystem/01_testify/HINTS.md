Hints for this exercise, from far to near. Take one at a time.

## The code is right, the test is not
Only invoice_test.go needs changes. Read each assertion and ask which one
could fail for the wrong reason.

## Order, type and error identity
assert goes on after a failure, so the next line can use a Line that was
never filled in. assert.Equal wants the expected value first and compares
types, and ErrBadLine is wrapped, so comparing it to the error directly fails.

## Three edits
Use require.NoError for the error check, with the import added. Compare
against an int64 value with the expected total first, and replace the Equal
on the error with assert.ErrorIs. Then remove the marker from the exercise
file.
