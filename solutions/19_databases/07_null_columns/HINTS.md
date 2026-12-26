Hints for this exercise, from far to near. Take one at a time.

## Which row breaks?
Run the test and read the error for the course with no description. Look at
the type the column is scanned into.

## Scan cannot put NULL into a string
You need an intermediate type that can say absent, and convert once at the
edge. The target type in Course is a pointer, so you only need to produce nil
or a pointer to the text.

## Scan into a sql.NullString, then convert
Scan the column into a sql.NullString. When Valid is true, point Description
at a copy of the String, and when it is false leave it nil.
