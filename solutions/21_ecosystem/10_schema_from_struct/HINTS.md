Hints for this exercise, from far to near. Take one at a time.

## What the struct says already
Print the schema that jsonschema.For makes from Reading, before you add any
rule. It has the types, the keys that must be there, and it refuses other keys.
One key is in the wrong list. Compare its struct tag with Seat in the header.

## One place for the rules
Rules starts with the schema that jsonschema.For makes, and sets the rules that
are still missing in its Properties. Parse knows none of them: it calls Resolve on
the schema that it gets, and lets the result check. If you check a rule with an if
in Parse, the other programs never hear of it.

## What Validate wants
Validate cannot look into a struct, and a struct has forgotten too much anyway:
a missing value and a 0 are the same in it. So Parse decodes twice, first into
an any for the check, and then into a Reading.
