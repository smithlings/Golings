# Predict before you run

Read the ticket in desk.go, then till3.log and the code. Write your answer under
each question and save. The runner does not run the tests until every question has
an answer. It keeps your first answers, so you can compare them with what the tests
show.

## What is the cause, and which earlier chapters does it come from?

All questions of a till share one channel for the answers. At 10:44:44 the lookup of coffee took 5
seconds, and Scan gave up after 2. That is as it should be (13_channels/03). But the clerk did
not know, and three seconds later he put the price of coffee into the channel. There is room
for one (13_channels/06), so he could go on.

The next question was answered with what lay in the channel. From then on, each question took the
answer to the one before, and left its own for the next. Nothing ever takes the extra answer out,
except switching the till off.

The second scan of coffee looks right, and is the first wrong one: it is the late answer to the
first scan. The second 1.05 for sugar is right by luck in the same way.

## In which file and line does it begin?

In desk.go, the line that makes answers. A channel says nothing about which question an
answer belongs to. If each question brings a channel of its own, the late answer lands where
nobody is looking.

till.go is where it shows, and where a patch is tempting. A longer patience only makes it
rarer. Emptying the channel before each question does not help either: when the next product is
scanned at once, the late answer has not come yet.

## Which clue points somewhere else, and what speaks against it?

The new price list. It is true that both came at the same time, and the import probably made the lookup
slow. But the prices themselves are right. Till 3 shows the right numbers next to the wrong
products, the other tills use the same list, and switching the till off and on
changed nothing on the server. Any other slow moment would do the same.

## Ready? Write yes below once your answers are final.

yes
