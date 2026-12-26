# Predict before you run

Read the ticket in shop.go, then payments.txt and the code. Write your answer under
each question and save. The runner does not run the tests until every question has
an answer. It keeps your first answers, so you can compare them with what the tests
show.

## What is the cause, and which earlier exercises does it come from?

"No answer" is an error, and the program takes it for "not paid". The manual says in 3.3
that it can be both. On Thursday the bank took the money for 20418, and only its answer
was late. The second try had a new number, 20419, so for the bank it was another purchase,
and it took the money again.

Trying again is right (10_errors/06: handle an error where you can do something about it).
What is missing is a way for the bank to see that it is the same purchase. The number is
that way, and we throw it away with each try.

Mr Oduya shows the other half. His first three tries had three numbers, and the bank took
the money for the first of them. Then he did what our page told him to do, and his next
try had a new number once more. So one number for the three tries is not enough. It has to
stay with the cart, and also after the cart is paid. Whoever presses once more then has the
same cart with the same number, and gets the order that is there already.

That the cart can remember a number is 06_structs/03: Checkout gets a pointer, so a number
that it writes into the cart is still there at the next call.

## In which file and line does it begin?

In pay.go, where newPayment counts s.last up. It is called for each try, and it reads as
if it only filled in a form. The number belongs to the purchase, so it has to be kept
where the purchase is: in the Cart.

The symptom shows at the bank, and the loop in pay looks guilty. Without the loop Mrs
Brandt would have been asked to try again, and she would have paid twice like Mr Oduya.

## Which clue points somewhere else, and what speaks against it?

The new button. A double click did call Checkout twice from Monday to Friday, and it was a
mistake. But the log has one "pay pressed" for Mrs Brandt, five seconds before the second
payment. Mr Oduya pressed twice, 82 seconds apart, after the repair, and because we asked
him to. Our orders are a clue too: two calls of Checkout that both succeed would have left
two orders, and each of them has one.

## Ready? Write yes below once your answers are final.

yes
