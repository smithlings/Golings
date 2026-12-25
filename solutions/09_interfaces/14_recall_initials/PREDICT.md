# Predict before you run

Read initials.go and initials_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Strings are bytes, from 03_loops/03: an index into a string gives one byte,
not one character.

## Where in the code?

The for loop in String. It goes through the name byte by byte, and
string(s.Name[i]) turns a single byte into text. The É of Émile is two bytes,
so the badge gets a wrong letter. A range loop over the name gives whole
characters.

## Ready? Write yes below once your answers are final.
yes
