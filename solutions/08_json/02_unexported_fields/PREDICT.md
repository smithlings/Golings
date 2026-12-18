# Predict before you run

Read session.go and session_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Does Decode or Encode return an error for the test input?

No. encoding/json skips the lowercase field without a word, tag or not.
Both calls return nil errors.

## What does Encode produce after the round trip?

{"id":"s-81"}. user_id was never decoded and is not encoded.

## Ready? Write yes below once your answers are final.
yes
