# Predict before you run

Read invoice.go and invoice_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## After dup.Number is set, is original.Number still "INV-1"?

Yes. Number is a string field, and the struct copy gave dup its own.

## After dup.Lines[0].Qty = 99, what is original.Lines[0].Qty?

99. The slice header was copied, but both headers point at the same array
of Line values.

## Ready? Write yes below once your answers are final.
yes
