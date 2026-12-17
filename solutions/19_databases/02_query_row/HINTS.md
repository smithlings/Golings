Hints for this exercise, from far to near. Take one at a time.

## Missing and broken look the same
CourseTitle hands back whatever Scan said. Run the test and compare the
missing-id case with what is expected.

## Scan reports no rows as sql.ErrNoRows
That is the database saying there is no such course, which is different from
a failure. Callers should be able to test for it with errors.Is, against the
package's own sentinel, and other errors should keep their cause.

## Branch on ErrNoRows, wrap in both cases
If errors.Is finds sql.ErrNoRows, return an error that wraps
ErrCourseNotFound with %w and includes the id. For any other error, wrap it
with %w and some context, without the sentinel.
