# Troubleshooting

[Getting started](getting-started.md#9-when-something-goes-wrong) lists the common error
messages. These are the slow, odd or untested parts. If an exercise looks wrong, open an
[issue](https://github.com/smithlings/golings/issues). Most of them are new.

- macOS, Windows, the checks on GitHub and the git hooks are untested. On Windows, use Git
  Bash or WSL if the runner misbehaves in PowerShell. The git hooks in `lefthook.yml` are
  POSIX shell, so they need Git for Windows or WSL.
- An exercise that gets a new number starts without your saved hints and predictions.
- The very first check builds part of the standard library. That took 45 seconds here. After
  that, the first check of each exercise takes about a second. The first exercises in
  19_databases and 27_beyond_rest take longer, because they compile the SQLite driver and
  the gRPC library.
- 29_on_your_own/02 and 03 start a program many times. That can take half a minute or more
  on a slow computer.
- 14_testing/04_temp_dir leaves a `report-test*` directory in your temp directory every time
  it runs unsolved. That is the bug it teaches. Delete them once you have solved it.
- 26_tooling/07_find_regression, 13_split_the_change and 14_keep_both_sides need git.
- 26_tooling/01_lost_hits fails `go vet` as shipped. That is the exercise.
- 26_tooling/03_slow_report runs on Go 1.27.5 only, because its answer depends on the
  release. With a newer Go, run `GOTOOLCHAIN=go1.27.5 go run ./cmd/golings watch`.
