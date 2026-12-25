Hints for this exercise, from far to near. Take one at a time.

## Which values can == not compare?

06_structs/06 has the list. Then ask who notices it here, and when.

## The text of a value is not the value

Two different values can print the same. Compare the values themselves, also those inside a
list, and those inside an object inside a list. From JSON, a list is a []any and an object a
map[string]any. reflect.DeepEqual compares two values of any type, with all that is in them.

## Write it or look it up

You can write a function for two any values with a type switch: a list, an object, and
everything else, where == is fine. A list calls the function for each value in it. Or
call reflect.DeepEqual, which does this for every type.
