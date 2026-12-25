The office gets a page on the internet that shows all rates. And the clerks may correct a single
rate when the bank made a mistake.

- All() gives every code with its rate, all from one moment. The loop over it writes the page,
  and with a slow visitor it may take a minute. Nobody waits for it meanwhile, not in Convert and
  not in Set, and the page does not change under way.
- Set(code, rate) changes one rate, or adds it when the code is new. The next Convert uses it.
  No Set and no list gets lost when they come at the same time.
- The page is opened about 500 times a second. The clerks correct a few rates a minute.
