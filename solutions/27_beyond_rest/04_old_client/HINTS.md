Hints for this exercise, from far to near. Take one at a time.

## Put the two contracts side by side

Compare old/order.proto and order.proto by number, not by name. For each number, ask
two things: what does an old till send there, and what does it read there?

## What the old till reads

It knows the numbers 1 to 4 of the reply. For the price that is number 3, a text. The new
contract still has it, marked deprecated, which only means that new programs should not use
it. The Shop has to fill it, next to price_cents. fmt has the verb `%02d` for a number with
at least two digits.

## What the old till does not send

It has never heard of slice_mm. `req.GetSliceMm()` gives 0 for that, the same as for a
client that sent 0. The field `req.SliceMm` is a pointer, and it is nil only when
nothing came. In that case, the bread gets what it always got.
