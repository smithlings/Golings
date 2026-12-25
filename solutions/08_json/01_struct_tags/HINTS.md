Hints for this exercise, from far to near. Take one at a time.

## Compare the keys in the test JSON with the Server fields

Check each key against the field it should fill. One pair does not line up.

## Matching is by key name, ignoring case

A key fills a field when the names match apart from case, or when a tag
names the key. The TLS field has no tag, and its name is not the key used
in the JSON.

## Tag the TLS field

Add a json tag to TLS with the exact key from the test input, in the same
style as the other two fields.

## Write Sample as you would write the file

Put a backquote at each end, delete the backslashes, and give each key its own line. The key for
TLS is the one from the tag.
