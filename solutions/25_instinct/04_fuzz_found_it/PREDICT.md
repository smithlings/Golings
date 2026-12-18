# Predict before you look

Read fields.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer.

## What do you think the fuzzer's input contains?

A backslash. Encode escapes commas but not the escape character itself, so
any field ending in \ is ambiguous. The saved input is a user "C:\" and an
action "export".

## What will Decode return for it?

One field, not two: ["C:,export"]. The trailing \ of the first field
escapes the separator after it.

## Ready? Write yes below once your answers are final.
yes
