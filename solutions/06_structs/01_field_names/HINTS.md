Hints for this exercise, from far to near. Take one at a time.

## Look at what the literal in Default lists

Compare the values in the braces with the fields of Server. Something
was added to the struct and the literal did not follow.

## Positional values must match every field in order

Without field names, Go pairs values with fields by position and wants
all of them. The new first field shifted everything, so the literal no
longer lines up.

## Name each field you set

Write each value as `Field: value` for Name, Host and Port. Leave TLS out,
since false is already its zero value.

## The log line shows values without names

{dev localhost 8080 false} has the fault of a positional literal: the reader has to know the order. The
header shows the two ways to print a struct.
