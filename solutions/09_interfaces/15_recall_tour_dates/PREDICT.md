# Predict before you run

Read concerts.go, day.go and concerts_test.go, then write your answer under each question and
save. The runner does not run the tests until every question has an answer. It
keeps your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Embedding, from 06_structs/05. The methods of an embedded field are promoted: they belong to the
outer type as well.

## Where in the code?

In concerts.go, the line with Day in the struct. It has a type and no name, so Concert gets Before, and
with it MarshalJSON and UnmarshalJSON. encoding/json asks each value whether it can write itself, and
now a Concert can. What it writes is its Day. The tag on the field is right, but nobody gets as far as
reading it.

With a name, Day Day, the field keeps its methods to itself. Next then says c.Day.Before(today).

## Ready? Write yes below once your answers are final.

yes
