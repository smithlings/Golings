# Predict before you run

Read aliasing.go and aliasing_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## After both WithArg calls in the test, what does oneline hold?

[git log --stat]. The slice base has room for more elements, so append does
not make a new array. Both calls write into the same place, index 2 of the
array behind base, and the second call overwrites "--oneline".

## Does base itself change?

No, base still reads [git log]. Its length is still 2, and a slice shows only
the elements within its length. The array behind it did change, at index 2,
where base does not look.

## Ready? Write yes below once your answers are final.
yes
