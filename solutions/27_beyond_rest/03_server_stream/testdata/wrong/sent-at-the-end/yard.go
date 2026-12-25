// Wrong: Watch collects the trip and sends it when it is over.

package serverstream

import (
	"context"
	"errors"
	"fmt"
	"io"

	"google.golang.org/grpc"
)

// Yard serves the depot's contract.
type Yard struct {
	UnimplementedDepotServer

	// Subscribe returns a channel with the arrivals of a line. The channel is closed
	// at the end of the trip. Call stop when you do not need it any more.
	Subscribe func(line string) (arrivals <-chan string, stop func())
}

// Watch answers the call from the contract.
func (y *Yard) Watch(req *WatchRequest, stream grpc.ServerStreamingServer[Arrival]) error {
	arrivals, stop := y.Subscribe(req.GetLine())
	defer stop()
	var names []string
	for {
		select {
		case <-stream.Context().Done():
			return stream.Context().Err()
		case name, ok := <-arrivals:
			if !ok {
				for _, n := range names {
					stream.Send(&Arrival{Stop: n})
				}
				return nil
			}
			names = append(names, name)
		}
	}
}

// Ride follows the next tram of a line and returns its stops up to last.
func Ride(ctx context.Context, client DepotClient, line, last string) ([]string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // ends the stream on the server when we get off
	stream, err := client.Watch(ctx, &WatchRequest{Line: line})
	if err != nil {
		return nil, fmt.Errorf("watch line %s: %w", line, err)
	}
	var stops []string
	for {
		arrival, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return stops, nil
		}
		if err != nil {
			return nil, fmt.Errorf("line %s: %w", line, err)
		}
		stops = append(stops, arrival.GetStop())
		if arrival.GetStop() == last {
			return stops, nil
		}
	}
}
