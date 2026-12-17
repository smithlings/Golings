Hints for this exercise, from far to near. Take one at a time.

## Both functions throw the Result away
Each ExecContext call returns something besides the error, and both functions
ignore it. Check what each function is meant to report.

## sql.Result has two numbers
LastInsertId gives the id of the new row after an INSERT. RowsAffected tells
how many rows an UPDATE changed, and zero is not an error to the database.

## Keep the result in both places
In AddCourse return the value from LastInsertId. In RenameCourse, if
RowsAffected is zero, return an error wrapping ErrCourseNotFound. Check the
errors from both result methods.
