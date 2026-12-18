The change asks the same questions about a user, and asks them for a
different reader.

{b} already keeps the findings apart from what is done with them. check
lists every problem with its field, and Validate is one reader of that list:
it takes the first. Problems is a second reader, a loop of four lines, and
the rules stay in one place. {a} answers the question and returns in the
same breath, so there is no list to read from. To add Problems you either
copy the four rules into a second function, and every future rule change has
to be made twice, or you pull the list out of Validate, which is turning
{a} into {b} under a deadline.

{a} is the better start when the next change is about when to stop, not
what to report. Say the checks start calling a database, such as an
email that must not be registered yet. {a} stops at the first problem and
never pays for the checks after it. {b} runs every check on every call just
to throw all but one away, and it would need a way to stop early that the
list was built to avoid.

Neither is wrong. Returning at the first problem is the simplest thing that
meets today's requirement. Keeping the findings as data is the cheap way
to meet the next requirement of showing more of them. Ask which of the two
the next change is likely to be.
