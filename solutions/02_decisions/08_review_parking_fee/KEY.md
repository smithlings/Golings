# Key

## fee.go:22-23
kind: problem
also: 24-25, 13
cue: number-edges
A car that comes at 19:00 and stays for 40 minutes pays 300. Yesterday it paid 200. The
evening was meant to make parking cheaper, and for everybody who stays up to an hour it
got more expensive.

The first case that is true wins, and this one is true for every evening, so the case for
60 minutes is never reached. "At most 300" is not a price of its own. It is a limit on the
price that the other cases have found, so it belongs behind the switch: if hour >= 18 {
fee = min(fee, 300) }. Moving the case one place down, below the 60 minutes, gives the
same prices with this price list, and goes wrong again when the 200 becomes 350.

## fee.go:32
kind: problem
also: 30, 37
cue: copied-value
Nobody gets a discount. := makes two new variables here, err and a second percent, and
both end at the closing brace of the if. The last line reads the first percent, which is
still 0.

The compiler says nothing, because the inner percent is used, in the condition below. With
var err error before it and = in place of := the number would arrive outside.

## fee.go:37
kind: problem
cue: number-edges
Between whole numbers, 450/100 is 4. So a card with 50 per cent takes 200 off where it
should be 225, and the customer pays 25 cents too much. The description drops fractions of
a cent, and this drops up to 99 cents before it multiplies.

Multiply first: fee*percent/100. The other prices, 200, 300 and 1200, are full euros and
come out right either way, which is why this can stay unseen for a long time. You only
meet it once the percent arrives here at all.

## fee.go:20-21
kind: fine
cue: number-edges
It leaves the function while all the other cases only set fee, and it skips the evening
and the card. Nothing can be taken off a price of 0, so there is nothing to skip. It also
has to be the first case, or an evening guest would pay for five minutes.

## fee.go:33-34
kind: fine
cue: discarded-error
The error is not passed on, and the customer pays the full price. That is a decision, and
the comment says so: any card with a number can be held in front of the machine, also that
of the library. The range matters as well. Without it, a card with 200 on it would give
money back.

## fee_test.go:20
kind: extra
also: 19
cue: weak-test
The only card in the tests is one that gives no discount, and the only evening is a long
one. So each new rule is tested where it cannot be wrong. check(180, 10, "50", 225) and
check(40, 19, "", 200) are both red.

## fee.go:18
kind: style
A default case with 1200 in it would show the whole price list in one place, and nobody
would have to look above the switch. Both do the same.
