# Predict before you run

Read the ticket in list.go, then saturday.txt and the code. Write your answer under
each question and save. The runner does not run the tests until every question has an
answer. It keeps your first answers, so you can compare them with what the tests show.

## What is the cause, and which earlier chapters does it come from?

All guests are decoded into the same variable g, and that has two effects.

Decode does not touch a field that is missing (17_http_client/03). Bell has no allergy in
the answer, so g keeps the "nuts" of Mara, who came before him.

For a list, Decode sets the length of the slice to 0 and fills its array again. The copy
of g in guests shares that array (05_slices/03 has the same with a sub-slice). So
each new guest writes his dishes over those of the guests before him. Ada's soup became
salad, then stew, then cake. Ivo's five dishes did not fit, so Decode took a bigger array
half way, and Tom and Zoe wrote into that one.

## In which file and line does it begin?

In bookings.go, at var g Guest above the loop. Inside the loop, each guest starts out empty
and gets an array of his own.

## Which clue points somewhere else, and what speaks against it?

The sorting. It is new and it is in the code that writes the list, but it moves whole
guests. It could put Bell on the wrong line, and it cannot give him Mara's allergy or turn
soup into cake.

The missing fields are a clue as well, but nothing about them changed on Friday. They only
show what the code does wrong now.

## The kitchen needs a safe list tonight. A colleague offers to change WriteList: if a guest has the same allergy as the guest one line above, it is not printed. What do you say?

Please don't. On Saturday's list no two lines in a row have the same allergy, so nothing would
change. In the order of the bookings it would remove the wrong entries, and also a right one
as soon as two friends with the same allergy sit together. That is the worse mistake of the
two. And Ada would still get cake: the list only prints what it is given.

## Ready? Write yes below once your answers are final.
yes
