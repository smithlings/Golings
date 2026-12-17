Hints for this exercise, from far to near. Take one at a time.

## Find where the handlers get their store

NewApp receives a store and then does nothing with it. The handlers reach
for something else that exists once per process.

## A method value is a handler that carries its receiver

a.listNotes has the same signature as a plain handler function, but it can
read fields of a. So the store can live in the App struct instead of a
package-level variable.

## Move the store into App

Give App a field for the store and set it in NewApp. Turn listNotes and
addNote into methods on *App, register them as a.listNotes and a.addNote,
and delete the package-level store.
