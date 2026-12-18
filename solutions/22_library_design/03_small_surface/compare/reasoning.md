The limit decides it, and it is about bytes and runes, not words.

{b} already works one rune at a time and knows how many bytes it has
written. The limit is one check before each write: if this rune, and the
"-" in front of it, would go past 30 bytes, stop. It can never cut a
character in half, because it only ever writes whole runes, and it never
leaves a "-" at the end, because the "-" is written together with the rune
after it.

{a} gets a new step at the end of the chain, and that step works on a
finished string of bytes. The obvious version, s[:30], passes every
English test and then cuts a Japanese character in half. Doing it right
means walking the string rune by rune again and trimming the "-" again,
work {b} gets for free. {a}'s steps hide where the bytes are, and here the
bytes are the requirement.

{a} is the better start when the change is about words rather than runes.
Say German titles must leave out der, die and das: {a} already has a point
where the title is a list of words, and dropping some is one more step
with Make untouched. {b} writes each letter as soon as it reads it, so it
would have to hold every word back until the word ends, a rewrite of the
loop.

Neither is wrong. A chain of small steps is easy to extend between steps.
A single pass is easy to extend inside the loop. Ask which of the two the
next change is likely to touch.
