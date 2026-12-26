// Wrong: the error of the call is ignored, so a failure looks like a parcel in no city.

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
	reply, _ := client.Locate(ctx, &LocateRequest{Number: number})
	return fmt.Sprintf("%s is in %s, %d days left", number, reply.GetCity(), reply.GetDaysLeft()), nil
}
