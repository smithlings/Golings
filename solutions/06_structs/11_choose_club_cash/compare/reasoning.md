{a} keeps the entries and nothing else. {b} keeps their sum as well, so it has the same
fact in two places, and every method that touches an entry has to touch the sum too. Both
are right as they stand, and both are short.

With money on its way there are two sums. {a} learns it in one place: the loop asks each
entry whether it counts. Change and Remove stay as they were. In {b} each method has to
know which of the two sums an entry belongs to, and Arrived has to move the amount from
one to the other. That is what sumFor is for, and a method that forgets to call it is
wrong only for open entries, which nobody notices before December.

What {a} pays is time. Adding up 400 entries took 0.2 microseconds on our machine, so a
club never sees it. Two million entries took 2 milliseconds. That is still nothing for one
page, and too much for a till that asks for the balance before each of 1,000 sales a
second. There {b} is right, and then it is worth a test that compares the kept sum with a
fresh one after every step, as the last test here does.

So start with {a}, and keep a sum only once you have measured that you need it. If you
took {b} because all changes go through these few methods, that is a fair reason too: the
fields are private, so nobody else can break the sum.
