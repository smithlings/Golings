# Predict before you run

Read lists.go and plans.txt, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## In each of the two plans, how many rows did Postgres read, and how many of them are on the page?

Plan 1 read all 200,000 rows of the table: 551 are on the page, and 199,449 were removed by the filter.
Plan 2 read 183,207 rows for a page with 20. The line with "Rows Removed by Filter" says so in both plans.

## The first plan does not use the index parcels_delivered. The second one does, and it is not faster. Why, in both cases?

Plan 1: the index is sorted by delivered, and the query asks for a date that is calculated from
delivered. Postgres cannot look that up, so it reads the table and calculates the date 200,000 times.

Plan 2: the index is used only for the order, not to find the shop. Postgres goes back from the
newest parcel and throws away every one that belongs to somebody else. It expected to meet 20 parcels
of the shop soon, because the shop has many. It does not know that they are all from January. So "Index
Scan" does not mean quick. The rows that were removed tell you.

With a range on delivered and an index on (shop, delivered), the same computer read
551 rows for the day and 21 for the shop. That took 0.4 and 0.07 milliseconds, not 72 and 54.

An index is not free: it takes space, and every new parcel has to go into it. For a table with a few
thousand rows, reading all of them is quick enough, and you would leave it as it is.

## Ready? Write yes below once your answers are final.

yes
