Ops is adding three settings to the runner, and wants two things.

- RETRIES (default 3, at most 10), BATCH (default 50, at most 1000) and
  TIMEOUT_SECS (default 30, at most 600) join WORKERS and QUEUE_DEPTH, in
  that order. Config gets the fields Retries, Batch and TimeoutSecs.
- Today a bad value fails the first time anyone tries to start the runner,
  and the next bad value only the time after. Load must report every bad
  value in one error.
- A new function, Describe() string, lists the settings for the --help text,
  one line per setting in that order: "WORKERS default 4 max 64".
