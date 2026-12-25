// I AM NOT DONE

// This is a small uptime monitor: a worker pool probes a fleet, an
// aggregator keeps numbers per host, and a reporter writes a table after
// every round. Each part passes its own tests. Joined, they fail -race.
//
// A race report names the two places that touched the same memory with
// nothing ordering them. That is where the memory was used, not
// necessarily where the bug is: the bug is where it started to be shared
// without anyone deciding who may touch it and when. Read the report as a
// clue. Follow the memory back from the lines it names to the point where
// it passed from one goroutine to another, and fix that hand-over. A lock
// added where the report points tends to move a race, not end it.
//
// Done when:
//
//   - TestMonitor passes under -race.
//   - The next round starts while the last report is still being written.
//   - Pool probes each host once, with at most Workers at a time, and wraps
//     ErrTimeout for slow hosts.
//   - NewAggregator turns each Result into HostStats in a Snapshot, Reporter
//     renders a Snapshot as a table, and Monitor ties them together.
//   - The exported types stay as they are.
package mixedracestats

import (
	"context"
	"fmt"
	"io"
)

// Monitor runs rounds of probes over Hosts and reports after each one.
type Monitor struct {
	Hosts  []string
	Pool   *Pool
	Stats  *Aggregator
	Report Reporter
	Out    io.Writer
}

// Run probes every host once per round, for rounds rounds, and writes a
// report to Out after each round. Rendering a big fleet takes a while (it
// sorts the latencies of every host), so reports are written on their own
// goroutine and the next round starts straight away. Run returns once the
// last report is written.
func (m *Monitor) Run(ctx context.Context, rounds int) error {
	snapshots := make(chan Snapshot, 1)
	reported := make(chan error, 1)
	go func() {
		var first error
		for s := range snapshots {
			if err := m.Report.Render(m.Out, s); err != nil && first == nil {
				first = err
			}
		}
		reported <- first
	}()

	err := m.rounds(ctx, rounds, snapshots)
	close(snapshots)
	if rerr := <-reported; err == nil && rerr != nil {
		err = fmt.Errorf("report: %w", rerr)
	}
	return err
}

// rounds runs the probes and hands a snapshot to the reporter after each
// round.
func (m *Monitor) rounds(ctx context.Context, rounds int, snapshots chan<- Snapshot) error {
	for round := 1; round <= rounds; round++ {
		for r := range m.Pool.Check(ctx, round, m.Hosts) {
			m.Stats.Record(r)
		}
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("round %d: %w", round, err)
		}
		m.Stats.EndRound()
		select {
		case snapshots <- m.Stats.Snapshot():
		case <-ctx.Done():
			return fmt.Errorf("round %d: %w", round, ctx.Err())
		}
	}
	return nil
}
