# Predict before you run

Read tillkeys.go, then write your answer under each question and save. The runner does
not run the tests until every question has an answer. It keeps your first answers,
so you can compare them with ours at the end.

## A guest has one coffee. A program runs `total := till.Total`, without brackets, and then the guest takes a second coffee. What does total() return?

2.80, the price of one coffee. till.Total without brackets does not call Total, but it does take the
receiver, at that moment. Total has a value receiver, so what it takes is a copy of the Till, and
the second coffee is not in it.

This is why the display says 0.00 all day: Display is called in the morning, when nobody has typed
anything. With a pointer receiver, func (t *Till) Total(), the same line would keep the pointer, and
total() would return 5.60.

## "void" can be written as (*Till).Void or as func(till *Till) { till.Void() }. When would you write the function literal?

When the key does more than the method, or something else. "coffee" has to know a number, so it
needs a literal: func(till *Till) { till.Add(280) }. The same is true when the types differ, for example when
Void one day returns an error and Press does not.

When the function only passes its arguments on to one method, (*Till).Void says that in fewer words, and
nobody can put the wrong till into it. In the shipped code a literal got the till and used another one, and the
compiler had no reason to complain.

Both pass here, and a team that finds the literal easier to read is not wrong.

## Ready? Write yes below once your answers are final.

yes
