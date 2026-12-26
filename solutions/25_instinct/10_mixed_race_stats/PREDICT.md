# Predict before you run

Read the four .go files, then write your answer under each question and
save. The runner does not run the tests until every question has an
answer.

## Run without -race, does TestMonitor pass or fail? Every time?

It nearly always passes, but not every time. The reporter is normally done
with a host before the next round changes its numbers. If the reporter is held
up for two rounds, the first report already shows hosts as DOWN, and the test
fails. We saw that in fewer than 1 of 100 runs on one machine and in about 5
of 100 with more processors in use.

## The race detector names two lines. In which files will they be, and is either of them the bug?

The write is in stats.go, in Record. The read is in the reporter's work: in
Status or Render in report.go, or in Uptime in stats.go. Neither line is the
bug, because Record holds the lock and the reporter reads only its own
snapshot.

The bug is in Snapshot. maps.Clone copies the map, but its values are
pointers, so the reporter reads the same HostStats that Record changes.
Snapshot has to copy each HostStats and the Latencies slice in it.

## Ready? Write yes below once your answers are final.
yes
