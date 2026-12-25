# Predict before you run

Read coupon.go and the status function in coupon_test.go, then write your
answer under each question and save. The runner does not run the tests
until every question has an answer. It keeps your first answers, so you
can compare them with what the tests show.

## What status does an expired code such as SPRING25 get, and why?

500. The text of the error contains "coupon expired", but %v copies only the
text and does not wrap ErrExpired. So errors.Is(err, ErrExpired) is false. The
function status in the test finds no match and uses its default case. %w would
wrap the error.

## Redeem("SUMMER50") returns an error whose text is exactly ErrUnknown's. What status does it get?

Also 500. errors.Is compares error values, not their texts. Every call of
errors.New makes a new value, so a second one with the same text is not equal
to ErrUnknown. Return ErrUnknown itself, wrapped with %w and the code.

## Ready? Write yes below once your answers are final.
yes
