Hints for this exercise, from far to near. Take one at a time.

## Build is a stub, so start from the manifest it should return

Read the tests for what must be in the JSON: the ID, the images, the skipped
lines, and the error when something was skipped. The doc comment says which
lines count as empty, skipped or normal.

## Each ingredient is one idea from this chapter

The ID is a version 7 UUID from the new package, the tag comes from the last
colon unless a slash follows it, and the JSON comes from encoding/json/v2,
which writes an empty slice as [] by default. Skipped is a nil slice until
something is added, which v2 marshals as [].

## Loop, sort each line into a bucket, then marshal

Skip empty lines, put a line with a space in Skipped, and parse the rest
into an Image. Marshal the manifest, and return the data in all cases. When
Skipped is not empty, return an error that wraps ErrSkipped alongside the
data.
