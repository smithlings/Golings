Ask for one hint at a time. The first two are for stage 1, the third is for stage 2, and the last one is for stage 3.

## Stage 1: read the expected receipt from the test
Look at the first test and work out what each line is made of: quantity,
name, an amount, and a final line for the total. Receipt(nil) tells you what
an empty list should produce.

## Stage 1: each line's amount is quantity times unit price
Add the line amounts to a running total while you write the lines to a
builder. The amounts are in cents but print as euros with two decimals, so
think about how 5 cents and 150 cents each come out. Put that formatting in a
small helper rather than repeating the arithmetic.

## Stage 2: what do the two formats share?
The rows look different, but the amounts in them are the same. Which part of
Receipt can the new function call as it is? Look at the last row in the test:
the field between the two commas is empty.

## Stage 3: half a euro below zero
Work out -50 / 100 and -50 % 100 in Go, on paper or in a small program. Which
of the two results has the sign, and where does it end up in the text? Then
try -250. Deal with the sign first, and the rest is an amount like any other.
