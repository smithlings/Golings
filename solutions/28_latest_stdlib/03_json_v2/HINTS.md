Hints for this exercise, from far to near. Take one at a time.

## Check which json package config.go imports

The doc comment lists what changed between v1 and v2. The tests fail on
exactly those differences: exact names, duplicate keys, and nil slices.

## Import the v2 package and use the functions, not a Decoder

With encoding/json/v2, Unmarshal and Marshal take the data directly. Options
are extra arguments, so the Decoder and its bytes.Reader are no longer
needed. Exact names and duplicate keys are the new defaults.

## Reject unknown members with an option

A key that matches no field is still ignored by default. Pass the option for
rejecting unknown members as an extra argument to Unmarshal, and the
wrong-case and misspelt keys are errors. Render needs no change once v2 is
imported.
