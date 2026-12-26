Hints for this exercise, from far to near. Take one at a time.

## Look at the variable err in Validate

Check its declared type, then check the type of the value Validate
returns. Note what gets stored in the result on the valid path.

## An interface holds a type and a value

An error interface compares equal to nil only when it holds no type and
no value. Think about what is put into the result when the pointer is
converted to error.

## Return a literal nil on the valid path

Do not keep a typed pointer around. Return the error value directly when
the email is empty, and return nil otherwise.
