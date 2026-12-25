Hints for this exercise, from far to near. Take one at a time.

## Read the saved input before the code

Open the file under testdata/fuzz/FuzzRoundTrip and run just that case with
-run. The failure message shows the fields, the line Encode wrote, and what
Decode made of it.

## Decode gives some characters a special meaning

Go through Decode with the line from the failure, character by character,
and note which ones it treats as more than plain text. Then ask whether
Encode protects every one of those, or only the separator. A seed in the test
fails for a second reason: look at what the loop makes of a byte that is not
valid UTF-8.

## Escape everything Decode reads specially

Encode has to write a field so that Decode reads back exactly what went in,
whatever the field holds. Add the missing escape to Encode, applied in one
pass, and leave the lines the table test expects unchanged. In Decode, both
special characters are single bytes, so nothing forces it to decode runes.
