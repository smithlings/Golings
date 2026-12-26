# Predict

Read changed.go, and answer before you run anything. A wrong guess is fine. Comparing it
with what happens is the lesson.

## before and after are both {"port": 8080, "hosts": ["a.example.com"]}. What happens?

The program stops with a panic: "comparing uncomparable type []interface {}".

For two slices, == does not compile (06_structs/06). Here the compiler sees only two any
values, and for those == is allowed. What is inside becomes known while the program runs.
If it is a slice or a map, there is no answer to give, and Go does not make one up. A
result of false would be wrong too, because the lists are the same.

## hosts was the text "a.example.com", and is now the list ["a.example.com"]. What happens?

It works, and returns ["hosts"]. With any, == first looks at the types. A text and a list are
different types, so the values are never compared.

That is why the program was fine for a year. It needs a list on both sides, so the release
that brought the first list still went well, and the one after that stopped.

## port was the number 8080, and is now the text "8080". What happens?

It returns ["port"]. A float64 and a string are different types, so the values are different,
although they look the same when you print them.

This is what the quick repair gets wrong. fmt.Sprint(old) != fmt.Sprint(value) never
panics, and it calls 8080 and "8080" the same, also ["a", "b"] and ["a b"].

## Ready? Write yes below once your answers are final.
yes
