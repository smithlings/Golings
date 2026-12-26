Hints for this exercise, from far to near. Take one at a time.

## Three stubs, one table
All three methods return not implemented. Do them in order, since the later
ones are variations of the earlier ones.

## Create, then Get
Create inserts with placeholders through ExecContext and reads the new id
from the result. Get uses QueryRowContext and Scan, and maps sql.ErrNoRows to
an error wrapping ErrNotFound.

## ByLevel returns a slice, safely
Query with a placeholder for the level and order by title. Close the rows
with defer, scan each row into a Course, and return rows.Err() at the end. No
match is an empty result and not an error.
