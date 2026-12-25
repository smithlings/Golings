# Predict before you run

Read session.go and session_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Does Decode or Encode return an error for the test input?

No, both return a nil error. The package encoding/json can only see exported
fields, those with a capital letter. It skips userID without an error, and the
json tag does not change that.

## What does Encode produce after the round trip?

{"id":"s-81"}. Decode did not fill userID, so the 42 was already lost there.
Encode skips the field too, so the output has no user_id at all.

## Ready? Write yes below once your answers are final.
yes
