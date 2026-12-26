Hints for this exercise, from far to near. Take one at a time.

## Bytes or characters

len and s[0] work on bytes. For text with accents or other non-ASCII
letters, one character takes several bytes. Look for a function in
unicode/utf8 that counts runes.

## Ranging decodes for you

When you range over a string, each step gives you a whole rune, not a
byte. That helps for Initial: you only need the first step, so you can return
inside the loop. The rune has to be turned back into a string. After the loop
comes one more return, for a string without any rune.

## Slice with the width

DecodeRuneInString gives the first rune and how many bytes it took. A
slice from the start up to that many bytes is the first character, without
converting anything. For the empty string, think about what that width is.
