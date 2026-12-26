Hints for this exercise, from far to near. Take one at a time.

## Read the second test

TestPackageName checks for a money directory and for names inside it.
The utils package says nothing about what it does, and its function
names repeat what the package would be called.

## A caller reads package name and identifier together

money.FormatMoney says money twice. In a package called money, the
functions can be called Format and Parse.

## Move the code, rename, update the import

Create a money directory with the package clause money, move both
functions there with shorter names, delete utils, and change the import
and the two calls in receipt.go. Mind that the import path now includes
the new directory name.
