// Wrong: an error that already has a code goes on to the client, with the text of another server.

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

// Office sells seats.
type Office struct {
	UnimplementedBoxOfficeServer

	// Save stores a reservation and returns the number of the ticket. Its errors
	// wrap ErrNoSeat, ErrTaken, the error of ctx, or something else.
	Save func(ctx context.Context, seat, guest string) (int32, error)
	Log  func(err error)
}

// Reserve answers the call from the contract.
func (o *Office) Reserve(ctx context.Context, req *ReserveRequest) (*ReserveReply, error) {
	if req.GetSeat() == "" || req.GetGuest() == "" {
		return nil, status.Error(codes.InvalidArgument, "seat and guest are required")
	}
	ticket, err := o.Save(ctx, req.GetSeat(), req.GetGuest())
	switch {
	case err == nil:
		return &ReserveReply{Ticket: ticket}, nil
	case errors.Is(err, ErrNoSeat):
		return nil, status.Error(codes.NotFound, ErrNoSeat.Error())
	case errors.Is(err, ErrTaken):
		return nil, status.Error(codes.AlreadyExists, ErrTaken.Error())
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return nil, status.FromContextError(err).Err()
	case status.Code(err) != codes.Unknown:
		return nil, err
	default:
		o.Log(fmt.Errorf("reserve %s: %w", req.GetSeat(), err))
		return nil, status.Error(codes.Internal, "the seat could not be reserved")
	}
}

// Book reserves a seat and returns the number of the ticket.
func Book(ctx context.Context, client BoxOfficeClient, seat, guest string) (int32, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	reply, err := client.Reserve(ctx, &ReserveRequest{Seat: seat, Guest: guest})
	switch status.Code(err) {
	case codes.OK:
		return reply.GetTicket(), nil
	case codes.NotFound:
		return 0, fmt.Errorf("book %s: %w", seat, ErrNoSeat)
	case codes.AlreadyExists:
		return 0, fmt.Errorf("book %s: %w", seat, ErrTaken)
	default:
		return 0, fmt.Errorf("book %s: %w", seat, err)
	}
}
