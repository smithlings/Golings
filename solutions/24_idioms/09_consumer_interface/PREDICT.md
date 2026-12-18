# Predict before you run

Read testdata/shop, then write your answer under each question and save.
The runner does not run the tests until every question has an answer. It
keeps your first answers, so you can compare them with what the tests show.

## How many methods must a test fake for billing implement as shipped, and how many does billing call?

Eight, because billing takes store.Store and a fake has to satisfy all of
it. Billing calls two: ListInvoices and GetCustomer. The other six exist
only to panic.

## If store adds a ninth method to Store, which packages must change?

Store and every package with a fake or mock of Store, including billing's
tests, though billing's code never calls the new method. With the
interface in billing, only store changes.

## Ready? Write yes below once your answers are final.
yes
