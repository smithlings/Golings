Hints for this exercise, from far to near. Take one at a time.

## Read the contract first

parcel.proto names the call, what goes in and what comes out. The Go names follow from
it: `days_left` becomes the field `DaysLeft`, and `req.GetNumber()` reads the field
`number`.

## One method is missing

"Unimplemented" is the answer of UnimplementedParcelsServer. It is given as long as
*Desk has no method called Locate. Copy the form of Greet from the header, and use the
names from parcel.proto. The place is in `d.Parcels`, under the number.

## Line is the other side

Line has no Desk, only a client. It calls `client.Locate(ctx, ...)` with a pointer to a
LocateRequest. When err is not nil, return "" and an error made with fmt.Errorf and %w.
Otherwise put the line together with fmt.Sprintf from the number and the two fields of
the reply.
