Hints for this exercise, from far to near. Take one at a time.

## Read the five rows of the stage 1 test

Two names fit and come back as they are. The other three get cut, and the
cut ones all end in the same way. Work out how many characters of the name
each result keeps.

## The ending counts toward the width

The result is at most width characters in total, and the three dots are part
of that. So the part of the name you keep is shorter than the width by the
length of the ending.

## Return early when it fits, otherwise cut and append

If the name is already within the width, return it unchanged. Otherwise keep
the first width minus three characters and add "...". This covers stage 1;
later stages bring new requirements, so write it cleanly and do not try to
guess them.
