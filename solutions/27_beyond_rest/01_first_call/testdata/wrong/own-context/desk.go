// Wrong: the call gets a ctx of its own, so it goes on when the caller has given up.

package firstcall

import (
	"context"
	"fmt"
)

// Place is where a parcel is.
type Place struct {
	City     string
	DaysLeft int32
}

// Desk answers questions about parcels.
type Desk struct {
	UnimplementedParcelsServer
	Parcels map[string]Place // by number
}

// Locate answers the call from the contract.
func (d *Desk) Locate(ctx context.Context, req *LocateRequest) (*LocateReply, error) {
	place := d.Parcels[req.GetNumber()]
	return &LocateReply{City: place.City, DaysLeft: place.DaysLeft}, nil
}

// Line describes one parcel for the customer.
func Line(ctx context.Context, client ParcelsClient, number string) (string, error) {
	reply, err := client.Locate(context.Background(), &LocateRequest{Number: number})
	if err != nil {
		return "", fmt.Errorf("locate %s: %w", number, err)
	}
	return fmt.Sprintf("%s is in %s, %d days left", number, reply.GetCity(), reply.GetDaysLeft()), nil
}
