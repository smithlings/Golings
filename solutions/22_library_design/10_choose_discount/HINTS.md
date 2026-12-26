Hints for this exercise, from far to near. Take one at a time.

## Run the second test

It adds up a cart with two discounts and shows what Total gave. Compare
that number with the price of the cart before any discount.

## Each discount is measured on its own

Percent and Fixed each look at the full price, and neither knows what the
other has taken off. Two of them can add up to more than the whole price.
The cap inside Fixed does not help when it is Percent plus Fixed.

## Cart.Total is where the sum is made

It subtracts every discount from the full price and returns whatever is
left. Make the result stop at zero there, after the loop.
