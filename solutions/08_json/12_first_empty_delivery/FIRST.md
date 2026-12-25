# First move: the deliveries have no address

A message from Tom, who plans the tours of a small courier service:

> Since this morning no delivery has an address. The drivers are phoning every
> customer. The deliveries come from Fernhill, a web shop. Our program asks theirs
> for the new ones every hour, from 06:00 to 20:00, and gets them as JSON. This is
> from our log:
>
>     Mar 11 20:00:03 import from fernhill: 31 deliveries, 0 errors
>     Mar 11 21:14:40 version 5.2 started
>     Mar 12 06:00:02 import from fernhill: 44 deliveries, 0 errors
>     Mar 12 07:00:02 import from fernhill: 18 deliveries, 0 errors
>
> The names and the numbers are right, only the address is empty in our list. Version
> 5.2 went out yesterday evening, with a new page for the drivers. So it must be that. I
> would go back to 5.1, but then they lose the page. What do I do first?

You can run any of these checks. They do not cost the same, and one check can decide what
the next one is worth.

Checks:

a. Go back to version 5.1 and wait for the next import. (an hour)
b. Ask Fernhill what they have changed. (a day)
c. Look at the deliveries of today in our database. (2 minutes)
d. Fetch the deliveries from Fernhill once by hand, and read the JSON as it arrives. (3 minutes)
e. Read what has changed in our program between 5.1 and 5.2. (20 minutes)

Causes:

1. A tag in our struct has a typing error since version 5.2.
2. Fernhill sends the address under another name now.
3. The customers of Fernhill left the field for the address empty.
4. The new page for the drivers does not show the address.

Before each move, write what you expect to see. Then write the letter of one check,
and the runner shows what it returns. Take as many moves as you need, and name the
cause when you are sure.

## Move 1

Expect: the JSON has no address in it, or it has one and we lose it
Check: d

## Move 2

Expect:
Check:

## Move 3

Expect:
Check:

## Move 4

Expect:
Check:

## Move 5

Expect:
Check:

## Cause

Cause: 2

## Next time
