Hints for this exercise, from far to near. Take one at a time.

## Read the failing output for starts_at

Compare it with the expected JSON for the Event that sets no start
time. Only one key differs.

## omitempty does not treat a struct as empty

The omitempty option only drops false, 0, empty strings, and nil or empty
slices, maps and pointers. A time.Time is a struct, so it is always written,
even at its zero value.

## Use the newer tag option

The tag option is `omitzero`, added in Go 1.24.
It asks whether the value is
the zero value, or has an IsZero method returning true. Swap it in for
omitempty on StartsAt only.
