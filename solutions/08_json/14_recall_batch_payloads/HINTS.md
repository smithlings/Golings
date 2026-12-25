Hints for this exercise, from far to near. Take one at a time.

## Look at what the first payloads contain

The failure shows an entry belonging to a different recipient. Find out
which entries are where, and at what point they change.

## The payloads are not as separate as they look

Each payload is encoded later, after Build has finished, so what it
holds then may differ from what you appended at the time. Think about
what append does when the slice has room to spare.

## Stop append from using the shared slice's spare room

Make the shared slice, as seen by append, either full or a separate copy
before each append. Then every recipient gets a fresh array of their own.
