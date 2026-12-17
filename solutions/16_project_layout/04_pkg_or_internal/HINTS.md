Hints for this exercise, from far to near. Take one at a time.

## Who is meant to import this code?

This is a billing service, not a library. No other module should rely on
its packages, yet the pkg directory invites exactly that.

## The go tool can enforce who imports

A package below an internal directory can be imported only from inside
the same module. Moving there turns a convention into a rule and lets you
refactor freely.

## Move both packages and fix main.go

Make internal at the module root and move config and invoices into it,
then delete pkg. Update the two import paths in cmd/billing-api/main.go.
