Ask for one hint at a time. The first is for both pages, the next two for one each, and the last is about the index.

## Look for the rows that nobody wanted
In each plan, compare "rows" with "Rows Removed by Filter". A condition under Filter is checked
on rows that have been read already. A condition under Index Cond decides which rows are read at all.

## The page of a day
The index is sorted by delivered. The query does not ask for delivered but for something that
is calculated from it, so the order of the index is of no use. How can you say "on this day" with
delivered alone on one side? Midnight is on two days if you are not careful, so look at the
end too.

## The page of a shop
Postgres walks through the index from the newest parcel back and looks at each one: is it from this shop?
For a shop that gets every fifth parcel this ends soon. For one that closed in January, it reads the whole rest
of the year. No other way of writing the query helps, because no index knows about shops.

## Two columns
An index on the shop alone finds its parcels, and then all of them must be read and sorted to find the last 20.
An index can have several columns. It is sorted by the first one, and for equal values by the next.
Which two do you need, and in which order, so that the 20 rows lie next to each other?
