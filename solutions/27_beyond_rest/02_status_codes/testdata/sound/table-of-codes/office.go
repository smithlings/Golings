// Sound: both directions read one table of errors and codes.

package statuscodes

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrNoSeat = errors.New("there is no such seat")
	ErrTaken  = errors.New("the seat is taken")
)

var known = map[codes.Code]error{
	codes.NotFound:      ErrNoSeat,
	codes.AlreadyExists: ErrTaken,
}

type Office struct {
	UnimplementedBoxOfficeServer
	Save func(ctx context.Context, seat, guest string) (int32, error)
	Log  func(err error)
}

func (o *Office) Reserve(ctx context.Context, req *ReserveRequest) (*ReserveReply, error) {
	if req.Seat == "" || req.Guest == "" {
		return nil, status.Errorf(codes.InvalidArgument, "seat %q, guest %q", req.Seat, req.Guest)
	}
	ticket, err := o.Save(ctx, req.Seat, req.Guest)
	if err == nil {
		return &ReserveReply{Ticket: ticket}, nil
	}
	for code, e := range known {
		if errors.Is(err, e) {
			return nil, status.Error(code, e.Error())
		}
	}
	if st := status.FromContextError(err); st.Code() != codes.Unknown {
		return nil, status.Error(st.Code(), "stopped")
	}
	o.Log(err)
	return nil, status.Error(codes.Internal, "sorry")
}

func Book(ctx context.Context, client BoxOfficeClient, seat, guest string) (int32, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	reply, err := client.Reserve(ctx, &ReserveRequest{Seat: seat, Guest: guest})
	if e, ok := known[status.Code(err)]; ok {
		return 0, fmt.Errorf("%w: %w", e, err)
	}
	return reply.GetTicket(), err
}
