Hints for this exercise, from far to near. Take one at a time.

## Read the expected receipt from the test

Look at the first test and work out what each line is made of: quantity,
name, an amount, and a final line for the total. Receipt(nil) tells you what
an empty list should produce.

## Each line's amount is quantity times unit price

Add the line amounts to a running total while you write the lines. The
amounts are in cents but print as euros with two decimals, so think about
how 5 cents and 150 cents each come out.

## Build the text, keep the formatting in one place

Write the lines to a builder, then the total line. Put the cents-to-euros
formatting in a small helper rather than repeating the arithmetic. This
covers stage 1; later stages bring new requirements, so keep what you write
clean and do not try to guess them.
