Hints for this exercise, from far to near. Take one at a time.

## A report is missing, and nobody complains

Merge returns no error. Which line of the code leaves out a report on purpose? Under which
condition does it do that?

## Look at what the map seen has in it

Print seen after two reports of the new server, and next to it the numbers that are in the
reports. With the old server, do the same.

## Who chose the type of run?

You did not write it down anywhere, so somebody else did. Print it with %T. Then decide what
the type should be, and say so before the report is decoded. If you do
that with a json.Decoder: it reads one value and stops, and json.Valid looks at the whole text.
