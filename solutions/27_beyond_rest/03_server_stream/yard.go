// One request can have many answers, each sent when it is known. In the contract that
// is "returns (stream Arrival)". The stream ends when the server method returns:
//
//	func (s *Server) Count(req *CountRequest, stream grpc.ServerStreamingServer[Number]) error {
//		return stream.Send(&Number{N: 1}) // one number, then the end
//	}
//
// The client receives until Recv returns an error. io.EOF means that the method returned
// nil. Count itself returns before the server has answered, so an error of the server
// method, even one from its first line, comes out of Recv:
//
//	stream, err := client.Count(ctx, &CountRequest{})
//	number, err := stream.Recv()
//
// A client can also leave, by ending its ctx. Then stream.Context() ends on the server.
// If nobody ends a stream, it stays open.
// In a select, a closed channel is always ready. Read it with `name, ok :=`.
//
// At the depot, streams pile up all day, although hardly anybody is watching.
//
// Ask yourself: What wakes up Watch when the client has left and no tram moves?
//
// Done when: Watch in Yard sends the arrivals of a line, Ride follows a tram up to a stop,
// and no stream stays open longer than it is needed.
//
//   - Watch sends each arrival at once. When the channel is closed, the stream ends
//     without an error.
//   - When the client leaves, Watch returns and calls stop, also when no tram moves. It
//     leaves no goroutine behind.
//   - Ride returns the stops up to and including last. If the tram ends its trip
//     earlier, it returns the stops until then, and no error.
//   - When Ride returns, its stream is over on the server too.
//   - If the stream breaks, or the ctx of Ride ends, Ride returns an error that wraps the
//     one it got.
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
