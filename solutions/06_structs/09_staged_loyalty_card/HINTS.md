Hints for this exercise, from far to near. Take one at a time.

## Stage 1: say no before you change anything

A purchase can be refused. If Buy has already changed something by then, you have to
change it back. What do you need to know before the first change? And which points may
pay for a purchase: do the new ones count?

## Stage 2: when a number is not enough

When a new stage asks a question that your struct cannot answer, look at what you threw
away. 12 points are one number, but 5 from March and 7 from June are two facts. Which
question does the new stage ask, and what would you have to keep to answer it?

If you keep a slice of structs, for _, p := range gives you a copy of each, and a change to p is
lost. Use the index, as in 06_structs/03.

## Stage 3: what has to stay

Play the example from the stage on paper, with one line for each purchase. When purchase 3 is
cancelled, 5 points go back to purchase 1 and 3 to purchase 2. Where would your program have to
have written that down, and when? A purchase that was thrown away because its points were used
cannot get them back.

## Stage 3: one entry for each purchase

Keep a list with one entry for each purchase, and never take one out. An entry can hold its day, how many
points it earned, how many of those are used, whether the rest has expired, whether it is
cancelled, and what it used itself: from which earlier purchase, and how many points. Used, expired and
cancelled are three facts. If two of them share one number, a later question cannot tell them apart.

What an entry can still give is then a small method, and Points adds that up. Buy goes through the list from
the oldest entry, takes what it needs and writes it down in both entries. Cancel first asks whether
somebody has used the points of this purchase. If nobody has, it gives back what the purchase itself has used,
each number to the entry that it came from.
