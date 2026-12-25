# Before you write code

This is a puzzle: the way to the answer is not given. Everything you need was in an
earlier chapter. Write your answer under each question and save. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with ours when you are done.

## Write down three requests about the phone number that mean three different things. What must each of them do?

{} leaves the number alone, {"phone": null} takes it away, and {"phone": "555 0199"} puts another one
there. So one field of a request has three states, and a string has room for only one of them, the
value.

## Which two of them look the same in your first idea?

It depends on the idea, and each of the usual ones loses a pair.

A struct with plain fields: left out and null both give "". So {} would empty the whole profile.

A struct with pointers: left out and null both give nil. Now {} is safe, and nobody can take a number
away.

Decoding straight into the old profile, as shipped: a field that is left out is not touched,
which is very nice. But for a string or a time, null means "do nothing" to encoding/json, so null and
left out are the same again. And Goal, which is a pointer, does become nil. A test with
that field alone would have been green.

## Who could tell you that a field was there at all?

Only the decoder has seen the request, so ask it. There are two ways, and both pass.

It calls UnmarshalJSON of a type of yours (08_json/08) when the key is there, also for null, and
does not call it when the key is missing. So a field type can note "I was called". Text, number and
date all need the same thing, and that makes it a generic type (11_generics/04).

Or decode into a map[string]json.RawMessage first. A map can say whether it has a key
(07_maps/01), and a RawMessage still says null. With four fields that is fine. With forty the
type is less to write.

The two differ in one thing. For a struct, "Phone" and "phone" are the same field, and for a map they
are two keys. So with the map, {"Phone": null} does nothing at all. Our app writes lower case, and
there it makes no difference. When you do not know who sends the requests, it does.

## The caller keeps the old profile and compares. Which field could change under his hands?

Goal. Patch gets a copy of the Profile, but the copy has the same pointer (04_functions/04).
When encoding/json finds a pointer that is not nil, it writes the number into what is there, and
that is the number of the old profile too.

## Ready? Write yes below once your answers are final.

yes
