# First move: the night job finds no file

A message from Mira, who runs the server of a garden shop:

> Yesterday I moved our night job to the new server. A timer starts it at two in the
> morning. It reads the price list of our supplier and updates the shop. Last night it
> stopped after a second, and says that a file is missing. This is the end of the log:
>
>     2026/03/10 02:00:00 night job 2.4 started
>     2026/03/10 02:00:00 shop: connected, 1204 articles
>     2026/03/10 02:00:01 orders: 17 closed, 0 open
>     2026/03/10 02:00:01 import prices: open : no such file or directory
>     2026/03/10 02:00:01 stopped: 1 of 3 steps done, mail sent to mira
>
> This morning I logged in on the same server and started the program myself. It
> worked, so the shop has today's prices. The place of the list is a setting,
> PRICE_LIST=/srv/shop/prices.csv. Tonight it has to work without me. What do I do
> first?

You can run any of these checks. They do not cost the same, and one check can
decide what the next one is worth.

Checks:

a. Look into /srv/shop: is the list there, who may read it, and when was it written? (1 minute)
b. Give the job the rights of the administrator, and let the timer start it. (10 minutes)
c. Start the program by hand with the name of a list that does not exist, and put its line next to the one from last night. (2 minutes)
d. Let the job write down its user, its folder and its settings, and compare them with yours. (15 minutes)
e. Start the program by hand as the user of the job, with sudo. (3 minutes)

Causes:

1. At two in the morning the list was not there, because the supplier was just sending a new one.
2. The user of the job may not read the list.
3. The job starts in another folder than you do, so it looks in the wrong place.
4. The job runs without a setting that you have.

Before each move, write what you expect to see. Then write the letter of one check,
and the runner shows what it returns. Take as many moves as you need, and name the
cause when you are sure.

## Move 1

Expect: the two lines differ only in the path, and the path shows where the job looked
Check: c

## Move 2

Expect: PRICE_LIST is missing or empty in the job
Check: d

## Move 3

Expect:
Check:

## Move 4

Expect:
Check:

## Move 5

Expect:
Check:

## Cause

Cause: 4

## Next time
