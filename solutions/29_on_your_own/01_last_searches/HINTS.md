# Hints

Ask for one hint at a time. The first two are about the list, the last two about the promise for the market day.

## Where does the list live?
A local variable in ServeHTTP is gone after the answer. Guide stays as long as the program
runs, so a field there can hold the list. Then the data for the template needs one more field,
and the page one more part after the results.

## Which order, and how many?
Put a new search at the front and cut the list after five. Leave the list alone when the word is
empty. In the template, range over the list as the results do, and html/template takes care of
text that looks like HTML.

## What is different on a market day?
Trying the page alone, you send one request after the other. Look at what net/http does when
many people send one at the same moment (18_http_server/07_course_store), and which of your lines
then run together.

## One step, not two
Adding the search and taking the list for the page have to be one step, or somebody else comes in
between. Let one method do both while it holds a sync.Mutex, and return a copy of the list. Then
the page is built from the copy, after the lock is free.
