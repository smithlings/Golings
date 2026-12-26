The change is more of the same thing, plus a second place that must list
the same things, and that favours the version that lists them once.

{b} keeps the settings in one table: name, default, maximum, and where the
value goes. Three more settings are three more rows. Reporting every bad
value means collecting the errors in the loop instead of returning from it,
a change in one place. Describe is a loop over the same table, so the help
text cannot name a default that Load does not use, or forget a setting
that Load reads.

{a} writes each setting as a call. That reads well for two, but now the
same five names, defaults and maximums are typed twice, once in Load and
once in Describe, and the next person to add a setting has to know about
both. Collecting all the errors needed a small closure, and it works, but
the list of settings is still in the code, not in data. Nothing fails if
Describe and Load drift apart.

{a} is the better start when the settings stop being alike. Say one must
be a duration such as "90s", one a yes or no, and the number of workers may
not exceed the queue depth: the table needs a parser per row and a
place for the cross-check, and soon each row is a small function that is
harder to read than the plain call it replaced. Ask whether the next
settings are more rows of the same shape, or something different.
