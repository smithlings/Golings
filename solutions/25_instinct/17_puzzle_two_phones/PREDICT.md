# Before you write code

This is a puzzle: the way to the answer is not given. Everything you need was in an
earlier chapter. Write your answer under each question and save. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with ours when you are done.

## Two phones meet. Milk is on the list of one and not on the other. What can have happened before? Find at least two stories.

Somebody added milk, and the other phone has not heard of it. Then milk has to be on both
lists. Or milk was on both, and somebody removed it. Then it has to be on neither.

The two lists look exactly the same in both stories. So no rule that compares only the
lists can be right, however clever it is. Something else has to be in the message.

## What is your first idea? Find a story in which it loses an item that somebody wants, or brings one back.

Sending the items brings back what was removed. A mark for "removed" helps, until somebody
wants to add the item again.

The next idea is often "the newest change wins", with a number that goes up with each
change. It looks finished. But both have milk, Anna removes it, adds it and removes it
again, and Ben adds it once. Anna has made three changes and Ben one, so hers look newer,
and Ben's milk is lost, although she could not know of it.

More changes do not mean that somebody knows more. What counts is, for each Add, whether
somebody who removed the item had heard of it.

## Carl was away for two weeks, and his phone still has the list from before. What must not happen when he comes back? What do the other phones have to know for that?

What was removed long ago must not come back from his phone. So the others cannot
forget an item when it is off the list. They have to know something about it that lets
them see that Carl's news is old.

That is the price: a phone that keeps a mark for each item grows a little for ever. For a
family it does not matter. The design in
`solutions/25_instinct/17_puzzle_two_phones/testdata/sound/forgets-the-removed` keeps only one
number for each phone instead.

## Which rule can you build and test first, before the difficult one? What do you have to change later?

One phone alone, and then phones that only add. For that, a message with the items is
enough, and Receive puts them all together. It is worth having, because reading, writing
and the damaged message are done with it.

Then comes Remove, and with it the form of the message has to change. It is good if only
Message and Receive know that form.

## Ready? Write yes below once your answers are final.

yes
