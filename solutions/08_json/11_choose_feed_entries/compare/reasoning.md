The question is whether you know all the fields.

As long as both programs are ours, you do. Then {b} is the better choice: the struct is a
list of what an entry has, the compiler finds a misspelled field, and decoding checks every
type at once. {a} has to do that one by one, with helpers for something that json does by
itself.

A struct also forgets. json.Unmarshal drops each field that it does not know, without an error,
and nobody at the site can tell that a photo is missing. With partners that is a loss, and a
new field in the struct for each of their ideas would always come too late. {a} did not have
to change for this at all: it only opens three fields and passes the others on. Its few new
lines are for the name of the partner.

A struct is also generous with names. For json.Unmarshal the fields "Text" and "text" are the same,
and the later one wins. One partner sends its text a second time as HTML, in "Text". Decoded
into the struct, that would have replaced the real one. The keys of a map are exact.

{b} can be saved, and you see how: decode into a map of raw pieces, take out the fields that
are ours, decode those into the struct, and put the result back over the pieces. That is a good
design when a program works with many of the fields. For three, {a} is shorter.

The shipped code is a third way, a map[string]any. It passes unknown fields on as well, but
it decodes them. Then a large whole number becomes a float64 and may come out as another one
(08_json/05). And each value needs a type assertion, where "missing" and "wrong type" look
the same. That was the bug.
