Hints for this exercise, from far to near. Take one at a time.

## Count the layers that retry

Start from the failing TestShopStack, which wires Cart over Client the way
the shop does. Look in both service.go and client.go for what happens after
a call fails.

## Retries multiply when layers stack

Each layer is correct when tested alone, but together every outer attempt
runs the whole inner loop. Decide which one layer should own the retrying:
which knows if a call is safe to repeat and how long to wait?

## Keep the loop where Client's own tests need it

TestClientRetries and TestClientGivesUp need Client to keep retrying, so the
loop goes from Cart. Cart then calls Price once per SKU and returns its
error wrapped, and the Time import is no longer needed there.
