The change is about how the discounts relate to each other, and that is
the one thing {b} has in plain sight.

In {b} the three discounts are three numbers in one function. "The larger
of two, plus the third, capped" is a single line of arithmetic, and the
whole policy reads in one place. {a} was built so that each discount knows
nothing about the others, and that was the point of it. Now the requirement
is about how they combine, so the interface has to learn a new idea:
which rules compete. Every rule type gets a new method, and Total grows
a loop with two branches to rebuild what {b} writes as max and min. The
abstraction was made for new rules, and the change is not one.

Three discounts that are written once do not need a list to be walked.
The list earns its place when rules keep arriving. Say a new seasonal
discount every week, each one independent, some of them switched on from
configuration: {a} takes one new type and one entry in the list, and Total
does not change. {b} would grow a branch per season in a function that
everybody edits, and nobody could tell which ones are still live.

Neither is wrong. An interface pays off when the next change is more of
the same thing. A plain function pays off when the next change is about how
the things fit together. Ask which one the next change is likely to be.
