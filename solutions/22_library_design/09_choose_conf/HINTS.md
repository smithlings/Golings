Hints for this exercise, from far to near. Take one at a time.

## Run the first test and read what Parse returned

The failure says which input was rejected. Compare it with the lines the
test file contains besides the settings.

## Not every line is a setting

Some lines in a settings file say nothing and are not mistakes. Parse
treats them like any other line, so it looks for an "=" that is not there.

## Skip those lines before looking for an equals sign

Trim the line first. If what is left is empty or starts with "#", go on to
the next line. Keep counting lines for those too, so an error still names
the line number a person sees in their editor.
