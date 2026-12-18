# Predict before you run

Read the four .go files, then write your answer under each question and
save. The runner does not run the tests until every question has an
answer.

## Run without -race, does TestMonitor pass or fail? Every time?

It passes, nearly every time. The reporter reads a few ints and a short
slice while the next round writes them; a torn or stale value would need
the two to meet on the same host at the same moment, and even then the
last report is written after the last round, so it is right. A monitor
that is correct only most of the time, and never in a test, is why CI
runs -race.

## The race detector names two lines. In which files will they be, and is either of them the bug?

One write in stats.go, inside Aggregator.Record, which holds the lock,
and one read in report.go, in Status, Render or Uptime, which has no lock
to take. Neither is the bug. Record is right to write under its lock and
the reporter is right to read the snapshot it was given. The bug is
Snapshot: maps.Clone copies the map, but its values are pointers, so the
"copy" hands the reporter the very HostStats that Record keeps changing.
Snapshot has to copy each HostStats, and the Latencies slice inside it,
so the reporter owns what it reads.

## Ready? Write yes below once your answers are final.
yes
