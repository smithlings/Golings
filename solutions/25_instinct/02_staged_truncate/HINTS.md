Ask for one hint at a time. The first two are for stage 1, the third is for stage 2, and the last one is for stage 3.

## Stage 1: read the five rows of the test
Two names fit and come back as they are. The other three get cut, and the
cut ones all end in the same way. Work out how many characters of the name
each result keeps.

## Stage 1: the ending counts toward the width
The result is at most width characters in total, and the three dots are part
of that. If the name is already within the width, return it unchanged.
Otherwise keep the first width minus three characters and add "...".

## Stage 2: what does len count?
len and a slice of a string count bytes, and é takes two of them. Look for
every place where your code counts or cuts. A conversion gives you the name
as a slice with one element for each character.

## Stage 3: where did the cut fall?
The first character that you drop tells you whether the cut is inside a word.
Only then go back, to the last space in the part you keep. There may be none.
Look also at what stands right before the dots.
