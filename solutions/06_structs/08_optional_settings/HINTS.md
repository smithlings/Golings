Hints for this exercise, from far to near. Take one at a time.

## Three questions for each field

What does the job say? If it says nothing, what does base say? And if neither says
anything, what should the result hold?

## Ask about nil, not about 0

For MarginMM, "is it set?" is a question about the pointer. Only when it is not nil
may you read the number behind it with a star. A 0 that you find there is as good as
any other number.

## Give the result its own number

merged.MarginMM = job.MarginMM copies the pointer, so both structs now lead to the
same number. Read the value with a star and make a new pointer from it. The third
form in the header takes any value, also one that you just read.
