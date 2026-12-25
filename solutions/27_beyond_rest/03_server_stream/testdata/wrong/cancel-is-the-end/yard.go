// Wrong: when the time is up, Ride returns half a trip and no error.

package serverstream

import (
	"context"
	"errors"
	"fmt"
	"io"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	for {
		select {
		case <-stream.Context().Done():
			return stream.Context().Err()
		case name, ok := <-arrivals:
			if !ok {
				return nil
			}
			if err := stream.Send(&Arrival{Stop: name}); err != nil {
				return err
			}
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
		if code := status.Code(err); errors.Is(err, io.EOF) || code == codes.Canceled || code == codes.DeadlineExceeded {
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
