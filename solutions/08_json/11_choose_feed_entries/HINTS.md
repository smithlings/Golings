Hints for this exercise, from far to near. Take one at a time.

## Which articles are missing?

The message is about tags. Think of an article that has none. In which ways can its JSON say
so, and what does the code get in each case?

## "Not there" and "wrong"

A type assertion with ok gives false in both cases. An entry without tags is fine, and one
whose tags are the text "news" is not. Where do you tell them apart?

## Or let the decoder do it

You know all four fields and their types. If you tell json.Unmarshal, it returns the errors
for you. What does it do with a slice when the field is missing or null?
