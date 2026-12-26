# About golings

golings lets you practise what a test can check: syntax, a small part of the
standard library, and some of Go's idioms. It does not teach most of what
makes someone good at Go (that comes with experience and really building something).
Taste, API design, knowing when an abstraction is worth its cost,
reading a codebase you did not write, and debugging something that only breaks
under real load are all things a green test cannot show you,
and I have not found a way to grade them by machine (Of course, you can try grading it against an LLM or asking someone for help).
The judgement chapters (22 to 25) and the exercises
[without code to fix](usage.md#exercises-without-code-to-fix) are my attempt to get closer,
on small cases.

This project will fail to teach a lot of what I wish it could. I hope to work on a way
to assess the reasons that the judging exercises ask for (the runner cannot tell a sound one
from an empty one), more practice in reading other people's code, and clearer ways to
show that a solution is good and not just passing. I cannot promise when, or that I
will get all of them right, and some may never be checkable by a runner at all.

Please do not read `list` as a measure of how much you know. A finished chapter means the
tests passed, not that you understand the idea well enough to use it on a problem nobody has
written an exercise for.

What I hope most is that you enjoy the process: the small moment when a
failing test turns green, or when a bit of Go you did not know makes a
function shorter. If you finish with a few of those, and then start a
program of your own, golings has done its job.

## Not included

- Setting up an editor. [This list](https://go.dev/doc/editors) has some with good support for Go.
- A guided course. Use the [Go tour](https://go.dev/tour) or a book alongside.
- A full introduction to HTTP or SQL. The READMEs of chapters 17 and 19 explain only the
  words you need for the exercises.
- unsafe, cgo, reflection and assembly.
- Instinct, at least not all of it. The triage, review and first-move exercises repeat the
  same warning signs in several chapters, and so does `drill`. The rest comes from practice,
  so build something of your own alongside and after golings. I may or may not create a
  Debuglings in the future, because I believe this is a skill worth teaching way beyond
  minor syntax.

## After the course

In `10_errors/18_your_first_program` you make a small program, and the text gives you the
steps. The last exercise, `29_on_your_own/03_from_an_empty_folder`, says only what a program
has to do. You make the folder, the files and the names. Take an evening or two for it.

After that, pick a small program that you would use yourself and start it the same way. This
time you also decide when it is done.
