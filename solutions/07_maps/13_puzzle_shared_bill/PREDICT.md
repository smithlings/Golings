# Before you write code

This is a puzzle: the way to the answer is not given. Everything you need was in an
earlier chapter. Write your answer under each question and save. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with ours when you are done.

## What has to be true of the parts, whatever the bill and the nights are?

Three things. They add up to the bill. Each is less than a cent away from what is exact. And who
stayed longer pays at least as much.

It helps to write these down before any code, because each of them is a test that needs no
expected numbers. You can try it with every bill from 0 to 400 cents.

## What is your first idea, and which bill breaks it?

Rounding each part breaks on 1000 cents for three: 333 + 333 + 333 is 999.

The usual next idea is to round, and to give what is missing to the last person. Seven people who
stayed equally long split 10 cents: each rounds to 1, and the last one pays 4. With 11 cents each
rounds to 2, and the last one pays -1.

There is a cleverer dead end: round the running total after each person, and let everybody pay the
difference to the one before. The sum is always right, and nobody is a whole cent off. But for 1 cent
and the nights 5, 5, 5, 5, 7, the third person pays the cent, and the one with 7 nights pays
nothing.

## Which part of the task can you do without rounding at all, and what is left then?

Everybody pays the whole cents of the exact part, cut off and not rounded. That is an integer
division, cents * nights / total, with no float (01_basics/06). Nobody pays too much yet, and
less than one cent for each person is left over.

So the question becomes a small one: some cents are left, fewer than there are people. Who
pays one more? Those who are furthest below their exact part. That is what the division
dropped, cents * nights % total. Whoever stayed longer is never behind somebody else with the same
whole cents, because more nights leave more over.

Another way, just as right: hand out the bill cent by cent, each time to the one who is furthest
below. It gives the same parts, with one round for each cent, and a bill may have almost a thousand
million of them. Begin with the whole cents, and only a few rounds are left.

One more dead end is hard to see: work out nights / total first, as a float. For 2,582,957.17 euros
and 734, 11 and 693 nights the first part is exactly 131,842,181 cents, and the float says
131,842,181.00000001. So it looks as if a piece of a cent was cut off, and that person gets the cent
that belongs to somebody else. Multiply first and divide last, with whole numbers.

## Two people stayed equally long, and one cent is left. Who pays it, and what if you ask again tomorrow?

Either of them. But a map has no order (07_maps/04), so without a rule it is Ada today and
Ben tomorrow, and the printed bill does not match the one in the mail. We take the first by name. What
the rule is matters little, as long as there is one.

## Ready? Write yes below once your answers are final.

yes
