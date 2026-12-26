# Predict before you run

Read invoice.go and invoice_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## After dup.Number is set, is original.Number still "INV-1"?

Yes. Duplicate gets a copy of the whole struct, and Number is a string inside
that copy. Setting it on the copy does not touch the original.

## After dup.Lines[0].Qty = 99, what is original.Lines[0].Qty?

99. The copy of the struct has its own slice, but a slice only points to an
array. Both slices point to the same array of Line values, so a change through
one of them shows in the other.

## Ready? Write yes below once your answers are final.
yes
