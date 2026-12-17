Hints for this exercise, from far to near. Take one at a time.

## billing.go cannot see what it needs in invoice

The compiler reports names it cannot reach. Look at which names billing
uses, and at how they are spelled in the invoice package.

## The first letter decides visibility

Only capitalised names can be used from another package. This applies to
types, functions, struct fields and constants alike.

## Export exactly what billing uses

Capitalise the two Line fields and the total function, and update their
uses inside invoice. Leave taxRate lower case: it is only used inside the
package.
