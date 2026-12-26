// Wrong: the hand-over is safe because nothing runs at the same time any more.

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
		if err := m.Report.Render(m.Out, m.Stats.Snapshot()); err != nil {
			return fmt.Errorf("report: %w", err)
		}
	}
	return nil
}
