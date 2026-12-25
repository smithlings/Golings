# Predict before you run

Read cache.go and cache_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

A struct that comes out of a map is a copy, from 07_maps/06.

## Where in the code?

The last three lines of Update. e is a copy of the entry. Update changes it and returns the new
value, so the till shows one less, and the map keeps the old entry. The next sale starts from
there again.

The first sale takes the other way through the function, which ends with c.entries[key] = e. That is
why the first number stays. The same line is missing at the end. In 07_maps/06 the compiler
refused stock[sku].Qty -= n. With a variable in between it has nothing to say.

## Ready? Write yes below once your answers are final.

yes
