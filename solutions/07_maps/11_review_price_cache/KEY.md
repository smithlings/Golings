# Key

## prices.go:32
kind: problem
also: 17, 39
cue: weak-test
The supplier's answer depends on two things, the product and the currency. The map
remembers only the product. A lamp costs 1240 cents in euros and 1190 in francs. The
first customer asks in euros, and from then on everybody who asks in francs pays 1240.
Nothing panics, and the number looks like a price.
The new test asks in euros only, so it stays green.

Ask of each map that stores answers: which question does the key stand for? Every
argument that can change the answer belongs in it. Here a struct with product and
currency would do as the key. If the shop sold in one currency only, the product
alone would be right.

## prices.go:27
kind: problem
also: 17, 22, 39
cue: nil-map-write
New makes the map, and this function does not. It is not a line that your colleague
changed, and that is the problem: a new field has to be filled wherever a Desk is
made. Reading from the nil map works, so the lookup in Price finds nothing and goes
on. After the supplier has answered, storing the price panics. No member sees
a price.

You find this by searching the file for Desk{, not by reading the green and red
lines. If NewForMembers called New and then set percent, one place would be enough.

## prices.go:49
kind: problem
cue: handed-out-state
A map that is returned is the same map, not a copy. The status page rounds the list
that it gets, and those are the prices that Price returns to the next customer. A lamp
for 1240 cents then costs 1200, or 12 if the page divides by 100, until the next
Forget.

maps.Clone(d.known) gives the page a copy of its own. If all callers only read, the
line could stay, and a comment should say so.

## prices.go:62
kind: fine
cue: nil-map-write
Deleting from a map while you range over it looks dangerous, and in some languages
it is. Go allows it: an entry that is deleted before the loop gets there does not come
up. On a nil map the loop runs zero times, so this also works for members.

## prices.go:54
kind: fine
cue: nil-map-write
len of a nil map is 0. So Count is right for a Desk that has no map yet, as its
comment promises. Only writing to a nil map panics.

## prices_test.go:19
kind: extra
cue: weak-test
The only new test asks for one product in one currency, from the Desk for all customers.
One more call with "CHF" and a second Desk from NewForMembers would have shown two of
the three problems.

## prices.go:60
kind: style
p could be called product, as in the rest of the file. The loop is four lines long, and
everybody can read it. In a review with three real problems, a remark like this makes
the others easier to miss.
