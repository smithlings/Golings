Hints for this exercise, from far to near. Take one at a time.

## Make the states visible

Write a small program that decodes {}, {"phone": null} and {"phone": ""} into the struct of your
first idea, and print it three times. Which two lines are the same?

## Who knows?

The information is lost in the moment when the request is decoded. After that, nothing can
bring it back. So the type that you decode into has to keep more than a value.
08_json/08 shows how a type reads its own JSON.

## A type that notices

When is the method UnmarshalJSON from 08_json/08 called for null, and when for a
field that is not there? Try it with a fmt.Println.

## Once, not four times

The fields are text, a number and a time, and what you have to keep is the same each time. That is what
11_generics/04 was for.
