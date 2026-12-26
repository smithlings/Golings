# Choose

Once your tests pass, the runner shows two versions of this package, A and
B. Both pass the same tests as yours. Read them, then answer below. Start the
first answer with A or B. There is no right answer and no score: what you
wrote first is kept, and the runner shows it next to what happened.

## A group with 700 campsites buys the program. Its head office wants one file with the bookings of all of them, about 2 million, and the name of the campsite in front. The server has 256 MB. Which do you change, A or B?

B, the version that sends each booking as soon as it is read.

## Why? One sentence.

Two million lines are about 80 MB, and the version that builds the file first holds all of them, for each visitor who presses the button.

## What would the office of a single campsite notice if its downloads came from B?

A failed export is only "download failed" in the browser. A, which builds the file first,
can still show a page with a sentence that helps.

## Which of these is yours closer to?

A

## Ready? Write yes below once your answers are final.
yes
