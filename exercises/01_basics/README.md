# Basics

You can solve every exercise of this chapter without this page. It is for the moment when
you ask yourself how to declare a name.

## Which form says what you mean?

| What you want to say | Form |
| --- | --- |
| never changes | `const daysPerWeek = 7` |
| starts empty: "", 0 or false | `var text string` |
| has this value now, inside a function | `guests := 12` |
| has a value, but `:=` would pick another type | `var count int64 = 512` |
| two short values that belong together, inside a function | `row, seat := 12, 4` |
| the same, outside a function | `var first, last = 1, 24` |
| several lines that belong together | `var ( ... )` or `const ( ... )` |

Outside a function there is no `:=`. And a value that is made while the program runs, such as
one from `errors.New`, cannot be a `const`.

## When `:=` meets a name that is there already

At least one name on the left has to be new. The others keep their variable and get a new
value, as `err` does here:

```go
first, err := strconv.Atoi(a)
second, err := strconv.Atoi(b)
```

Inside an `if` or a loop it is different. There `:=` makes new variables, even when the name
exists outside, and they end at the closing brace. The outer one keeps its old value. That is
easy to miss, because the compiler often says nothing.

The language specification has it all in
[Short variable declarations](https://go.dev/ref/spec#Short_variable_declarations).
