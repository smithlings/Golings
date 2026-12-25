Hints for this exercise, from far to near. Take one at a time.

## The second call changes the first call's answer

PageLink writes to what it was given and to a package-level value, so every
call leaves a mark for the next. Check which assignments copy a value and
which copy a pointer or a map.

## u := base and q := defaultQuery share, they do not copy

Both are references, so setting a field or a key changes the original. Go
1.27 gave URL and Values a method that makes a deep copy.

## Copy both before you change them

Make u and q from Clone calls on base and defaultQuery, and the rest of the
function can stay as it is.
