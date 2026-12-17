Hints for this exercise, from far to near. Take one at a time.

## Read the two callers of Format

Look at ReceiptLine and ReportCell side by side with the doc comments. Ask
which call really asks for what its comment promises, and what the bare true
and false say to a reader.

## Name the options instead of passing booleans

A small struct whose fields are named after each option makes a call say
what it asks for, and a zero value means the defaults. Format takes the
struct in place of the two bools.

## Fix both callers while you are there

Add a struct type with fields for the symbol and for the thousands grouping,
and pass it to Format. Then check each caller against its doc comment: the
receipt wants the currency and no grouping, the report cell wants grouping
and no currency.
