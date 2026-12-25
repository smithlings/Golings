# Predict before you run

Read testdata/shop, then write your answer under each question and save.
The runner does not run the tests until every question has an answer. It
keeps your first answers, so you can compare them with what the tests show.

## How many methods must a test fake for billing implement as shipped, and how many does billing call?

Eight, and billing calls two of them: ListInvoices and GetCustomer. Its
functions ask for a store.Store, so a fake needs every method of that
interface. In the shipped fake the other six only panic.

## If store adds a ninth method to Store, which packages must change?

store and billing. In store, pgStore and MockStore need the new method. In
billing, only the fake in the test needs it, although billing never calls the
method. When billing has its own small interface, only store changes.

## Ready? Write yes below once your answers are final.
yes
