Support wants three things from the feedback board:

- The list shows how long ago each message was posted, after the time:
  "love it (2026-03-01 08:30, 90 min ago)".
- Every handler writes one line to a log the operators pass in, using an
  *slog.Logger: "feedback listed", "feedback added" and "feedback counted",
  each with n, the number of messages.
- A new GET /feedback/count answers with the number of messages as plain
  text.

NewApp takes the logger as a third argument.
