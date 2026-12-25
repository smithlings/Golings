# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until every question has an answer.
It keeps your first answers, so you can compare them with what the tests
show.

## Which idea from an earlier chapter do you think this is?

Unexported struct fields, from 08_json/02: encoding/json cannot see a field
that starts with a small letter.

## Where in the code?

The field csrfToken in Account. json.Marshal in Handler skips it, although it
has a json tag, so the page scripts never get a token. Rename it to CSRFToken
and keep the tag.

## Ready? Write yes below once your answers are final.
yes
