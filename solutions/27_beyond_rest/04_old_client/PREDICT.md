# Predict before you run

Read shop.go, order.proto, old/order.proto and careless/order.proto, then write your
answer under each question and save. Leave shop_test.go for later. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with what the tests show.

## A shop uses careless/order.proto and replies with product "rye", count 3, price 1020, allergens "nuts" and shop "Harbour". What does an old till read as bread, count, price and note? Does it get an error?

bread "rye", count 3, price "" and note "nuts". There is no error. Number 3 now holds a
number where the till expects a text, so the till skips it. Number 4 was given to
something else, so the till prints the allergens as a note. It skips number 5, which it does not
know.

## Which of these mistakes would the bakery notice last, and why?

The number 4 that was used again. An empty price is seen at the first customer. A wrong
text on the receipt looks like a note that somebody wrote.

## An old till orders 2 rye breads from the new Shop. How is the bread cut today?

Not at all. The till sends no slice_mm, GetSliceMm reads that as 0, and 0 means that the
bread is not cut.

## order.proto says "reserved 4". What does that line prevent?

That somebody gives the number 4 to a new field. The generator refuses such a file. Old
tills would read the new field as a note.

## Ready? Write yes below once your answers are final.
yes
