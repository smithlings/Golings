Hints for this exercise, from far to near. Take one at a time.

## A function that calls itself
A field can have fields inside, and those can have some too. Write a function
that gets a SelectionSet and a number: how many times all of it is needed. For
the query itself that number is 1. Each field adds the number to the cost.

## What is inside a list
Before the function calls itself for the SelectionSet of a field, the number
grows: multiply it by what rows gives for that field. Pass the variables on to
rows. The field itself still costs only the number from outside.

## Fragments
Tell the three kinds apart with a type switch. A fragment costs nothing itself,
so only the fields in its SelectionSet count, with the same number as around it.

## When to stop
Adding up everything and comparing at the end takes forever for the text in the
last test, and a very high cost does not even fit in an int. Your function knows
much earlier that the query is too expensive. Let it return a bool that says so,
look at that bool after each call, and leave the loop at once.
