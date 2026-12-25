Hints for this exercise, from far to near. Take one at a time.

## Compare the failing references with the passing ones

The plain cases pass. The failures are the references that contain a
registry port, where the name itself holds a colon.

## The tag is after the last colon, if it is a tag at all

Splitting at the first colon cuts inside the registry host. A new function
in strings splits around the last separator instead. But a colon followed by
a path is a port, not a tag.

## Cut from the end and check what came after

Use strings.CutLast on the colon. If nothing was found, or the text after it
contains a slash, the whole reference is the name and the tag is "latest".
