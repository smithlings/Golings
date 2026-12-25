# Before you write code

This is a puzzle: the way to the answer is not given. Everything you need was in an
earlier chapter, or is in the header. Write your answer under each question and save. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with ours when you are done.

## Say it in your own words: what must never happen to a visitor?

Three things. He must not wait for somebody else's page. He must not get an error because
another visitor left. And he must not be kept when he wants to leave himself.

The last two pull in different directions. One says "the fetch goes on", the other says
"I do not". That is the sign that a visit and a fetch are two things with a life of their
own, even when the first visit starts the fetch.

## What is the smallest version that would be useful, and what does it leave out? Which parts have you built before?

A map from path to page with a mutex around it (12_goroutines/02). It fetches a page
once if the visitors come one after the other. It leaves out the hundred who come
together.

The next part is an entry in the map for a page that is still on its way, with a channel
that is closed when the page is there. Everybody can wait on that (13_channels/02). Then
comes the select with the visitor's own ctx (13_channels/05), and last the failures.

## What is your first idea for the hundred, and what does it do when the first of them leaves?

A dead end that nearly everybody tries: keep the mutex locked while fetching. The hundred
get one fetch, but visitors of every other page wait too, and nobody who waits for a lock
can leave.

The second idea is better: the first visitor fetches and the others wait for his result.
But his ctx goes into the fetch, so when he closes the browser, 99 people get "context
canceled". And if he fetches with a ctx that does not end, he cannot leave.

So the fetch gets a goroutine of its own and a ctx that belongs to no visitor.
context.WithoutCancel makes one that keeps the values of ctx and drops its end. That
goroutine is no longer under net/http, which catches a panic in a handler. A panic there
stops the whole server, and that is why one of the tests causes one.

Stopping the fetch when the last visitor leaves is good too. Then count the visitors
under the same lock, and take the entry out of the map before you cancel, so that a
newcomer cannot join a fetch that is already over. The package
golang.org/x/sync/singleflight does the sharing, but the rest is still up to you.

## Ready? Write yes below once your answers are final.
yes
