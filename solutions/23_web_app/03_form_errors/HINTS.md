Hints for this exercise, from far to near. Take one at a time.

## Two things differ from the test, status and what is shown

The failing case answers with a short plain error, not the form. And
separately, the query-string case is accepted when it should count as
missing.

## Where does each form value come from?

FormValue looks in the URL query as well as the body. There is a sibling
method that reads only the POST body.

## Render the form again with a 422

On a validation error, set the status to 422 and run the page template with
a view that holds the typed values and the errors from Validate. Write the
status before the body. For the query case, read the fields from the body
only.
