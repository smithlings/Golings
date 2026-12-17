Hints for this exercise, from far to near. Take one at a time.

## Start with the two types

Write TextFormatter and JSONFormatter so they have the Format method from
the interface. Write comes after.

## The JSON needs the right key names

Build it with encoding/json, and give each Entry field a tag so the keys
come out as time, level and msg. The Time field is encoded in RFC 3339
format by default.

## Write formats and writes each entry

For the text format, join the RFC 3339 time, level and message with
spaces. In Write, loop over the entries, call Format, write the line plus
a newline, and return at the first error.
