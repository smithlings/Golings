# Key

## 1
verdict: fine
cue: check-then-act
Counting first and inserting afterwards is how a club ends up with 23 children. Here both
are one statement. SQLite runs one writing statement at a time, so nobody can take a
place between the count and the insert. Pressing twice changes nothing either: the
primary key refuses the second row, and the second answer still finds the child in the
club.

The query after it is a second step, but nothing is decided on it that could be out of
date. It only asks whether this child is in. The verdict rests on the sentence about
one writer. PostgreSQL, with its normal settings, lets two such statements count at the
same time, and both see 19. There you would lock the row of the club first.

## 2
verdict: broken
cue: zero-or-absent
Atoi("") returns 0 and an error, and the error is thrown away. A pupil who was ill gets an
entry with 0 points. The parents read a 0, and the average of the class goes down with it.

"Only digits can arrive" sounds like a reason to ignore the error, and it is why such a
line passes a review. But the empty field is no mistake of the teacher. It is an answer,
and it means something else than 0. Read the text of the field first, skip the pupil when
it is empty, and report every other error, since a request need not come from this form. If
a missed test counted as 0 points, the result would be right.

## 3
verdict: broken
cue: untrusted-input
Somebody thought of this attack, and the check stops https://evil.invalid. It does not stop
//evil.invalid/marks. An address that starts with two slashes keeps the https and names a
new host. So a mail with a link to /signin?next=//evil.invalid/marks shows the real
sign-in page of the school, and after the right password the parent lands on a copy that
says "wrong password, please try again".

The value came through our own form, and still a stranger wrote it. Refusing "//" is
not enough either, because browsers read /\ in the same way. It is safer to say what is
allowed: a short list of pages, or a name such as "marks" that the server turns into a
path.

## 4
verdict: fine
cue: untrusted-input
Words from a stranger reach the database and the page, so it is right to stop here. Follow
them. For the database they are the value behind the question mark. The two percent signs
are glued to that value and not to the SQL text, so a quote in it is only a quote. On
the page, html/template turns < into &lt;.

Form and method are right too. A search changes nothing, and with a GET the words are in
the address, so a parent can save the search or send it to somebody. That would be the
wrong choice for words that nobody else should see, since addresses end up in logs and in
the history of the browser.

## 5
verdict: depends
cue: handed-out-state
The fact that decides it is whether the layout shows anything about the person who asks. If
it has a line such as "Hello, Ms Berg" and a link to her child, then for a minute everybody
gets the page of Ms Berg, also a visitor who is not signed in. If the layout is the same for
all, this is a good answer to the rush at eight.

What gives it away is that the request goes into render, while the stored page is kept
without any part of it. Whenever you keep an answer, ask what decided it, and look for all
of that in the way it is found again. Often the layout is neutral at first, and a year later
somebody adds the greeting who never opens this file.

## 6
verdict: broken
cue: shared-backing-array
The comment is right about the title. But Menu is a slice, and its copy points to the same
array. That array has room for ten links and holds three, so append does not make a new one.
Every request writes its extra link into place four of the same array. When a teacher and a
parent open the page at the same time, the teacher can get "My children", and the race
detector reports it.

With one visitor at a time all is well. If NewSite had written the menu as a literal with
three links, there would be no room left, and each append would copy. That is luck, and
slices.Clone or a slice cut with a full slice expression says it on purpose.

## 7
verdict: fine
cue: zero-or-absent
A field that is missing and a field that is empty both give "", and the code does not tell
them apart. Here it does not have to. The only way to say no in this form is to leave the box
empty, and then nothing arrives. A mother who takes her permission back sends exactly such a
request, and false is what she wants to be stored.

A check like "the field is missing, so change nothing" looks more careful and would break it:
nobody could ever take a yes back. Also look at the direction of a mistake. A broken
request ends as a no, and a photo too few harms nobody. The verdict would change
if the office wanted a list of the parents who have never filled in the form.

## 8
verdict: broken
cue: untrusted-input
The ID cannot be guessed, but it does not have to be. A pupil opens the site in the library,
reads the cookie in the tools of the browser and goes home. Later a teacher signs in at the
same computer. Her name is stored under the ID that the pupil wrote down, and from then on his
own browser at home is signed in as the teacher, until she signs out.

The ID proved nothing before the sign-in, and it is worth a password afterwards. So the
moment somebody becomes more than a visitor needs a new ID, and the old one is forgotten.
The chosen language can move along. This is easy to miss, because no line is wrong. A line
is missing.

## 9
verdict: fine
cue: discarded-error
page.WriteTo(w) returns an error, and nobody looks at it. Ask who could do something about it.
At this point the whole page is ready in memory. Writing it fails when the visitor has gone or
the network broke, so nobody is left to read an error page, and nothing went wrong on our side.

The errors that matter are the two before it, and both are logged and answered with a 500.
The buffer is what makes that possible: a template that fails in the middle has not sent
anything yet. If the template wrote to w directly, its error would arrive together with
half a page and a status of 200. For a download that
somebody pays for, you would want to know.

## 10
verdict: broken
cue: repeated-effect
The virus check does what a parent would do: it sends a GET to the link. The code fits, and the
child is out of the choir before anybody has read the mail. The parents say that they never
clicked, and they are right.

Programs open addresses all the time, to check them, to show a preview or to load a page early.
They may do that, because a GET promises to change nothing. The code in the link says for whom
the request is, and not who sent it. So let the GET show a page with one button, and let the
button send a POST. A link that only shows
something, such as the dates of the concerts, can stay as it is.
