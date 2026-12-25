# Predict before you run

Read conversions.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What does Label(8080) return as shipped?

"port " followed by one Greek letter, ᾐ. string(rune(8080)) does not write the
digits of the number. It gives the character that has the number 8080 in
Unicode. strconv.Itoa gives the digits.

## What does ToWire(70000) return as shipped?

4464 and no error. A uint16 has 16 bits, so it can count from 0 to 65535 and
then starts again at 0. 70000 is 65536 + 4464, and only the 4464 is left. The
conversion itself never reports that, so the caller gets a wrong port that
looks like a real one.

## Ready? Write yes below once your answers are final.
yes
