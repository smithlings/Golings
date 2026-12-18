The three lists are the same problem, and the change is about the problem,
not about one list. That is where one shared function pays.

{b} already keeps the idea of "best" in one place and passes in only what
differs: how two items compare. Keeping every tie is a second small
function next to it, written once and tested once. The three new exported
functions are one line each.

{a} repeats the loop in each list, so the new rule has to be written three
times. The rule is not trivial: a better item must throw away the ties
collected so far, and an equal one joins them. Forgetting the reset in one
copy gives a wrong answer for that list only, and the other two tests pass.
The three copies were cheap while the loop was four lines. They are not
cheap when the loop is a rule.

{a} is the better start when the three lists start to differ. Say flights
must skip the ones with more than two stops and rooms must break ties by
name: each function is then its own small story, and the shared helper
would grow a parameter for every difference.

Neither is wrong. A type parameter pays off when the next change applies to
all the types at once. Ask whether the next change will treat the three
lists alike.
