# Predict before you run

Read the ticket in job.go, then nightly.log and the code. Write your answer under
each question and save. The runner does not run the tests until every question has
an answer. It keeps your first answers, so you can compare them with what the tests
show.

## What is the cause, and which earlier chapters does it come from?

The context that reaches the mail provider has already ended. Run asks the suppliers in
an errgroup (21_ecosystem/03), and errgroup.WithContext returns a new context for the
work of the group. That one is cancelled when the first function fails, and also when
Wait returns, however well everything went. The := gave the new context the name ctx, so
from that line on the ctx of the caller was out of reach (04_functions/02 shows the
same with a named result). A cancelled context stays cancelled for everything made from it
(13_channels/05), so the 30 seconds in sendSummary never begin.

## In which file and line does it begin?

In job.go, the line g, ctx := errgroup.WithContext(ctx). summary.go only shows the
symptom. The group's context needs a name of its own, or the group moves into a function
of its own.

## Which clue points somewhere else, and what speaks against it?

The outage at the mail provider. It is real, and it falls on the first of the bad nights,
but the mails are missing on Tuesday, Wednesday and Thursday too. The new limit of 30
seconds is the second one. A limit that runs out says "context deadline exceeded". The
log says "context canceled", so somebody called cancel.

## Ready? Write yes below once your answers are final.
yes
