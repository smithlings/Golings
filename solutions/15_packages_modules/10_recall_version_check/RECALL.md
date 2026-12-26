02_decisions/02_short_circuit

There the guard was a check for nil, here it is a length. The rule is the same: what
makes the next step safe has to stand to the left of it. Both orders give the same
answer for every input that does not panic, so tests with only ordinary input see no
difference. A recover in PatchRelease
would make the tests pass too, but it also hides the next mistake. When you review a line with &&, read it from the left and ask at each step
whether it can fail already.
