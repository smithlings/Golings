# Predict before you run

Read coupon.go and the status function in coupon_test.go, then write your
answer under each question and save. The runner does not run the tests
until every question has an answer. It keeps your first answers, so you
can compare them with what the tests show.

## What status does an expired code such as SPRING25 get, and why?

500. The message says "coupon expired", but %v formats ErrExpired into
text and keeps no link to it, so errors.Is(err, ErrExpired) is false and
the handler falls through to the default case.

## Redeem("SUMMER50") returns an error whose text is exactly ErrUnknown's. What status does it get?

500 as well. errors.Is compares values, not messages. errors.New returns a
new pointer each call, so a second errors.New("unknown coupon") never
equals ErrUnknown. It also lacks the code, which the test asks for.

## Ready? Write yes below once your answers are final.
yes
