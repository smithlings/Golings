Hints for this exercise, from far to near. Take one at a time.

## Compare the JSON with what the struct says it should hold

The body is written without error and "name" is there, but "csrf_token"
never shows up. Print what json.Marshal gives for an Account and compare it
with the struct.

## Look at the fields of Account closely

The tags are spelled correctly, so the problem is not the tag. Compare the
two fields: what differs between the one that appears and the one that does
not?

## encoding/json only sees exported fields

A field whose name starts with a lower-case letter is skipped without any
error, tag or not. Make the field exported and update NewAccount to match.
