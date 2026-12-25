Hints for this exercise, from far to near. Take one at a time.

## Count who defines the abstraction, and who needs it

Start in testdata/shop with store/store.go and the test file in billing. The
package that implements a type exports a big interface, and billing's fake
has to cover all of it.

## The user of a value declares the interface

Billing only calls a couple of Store methods. The interface for those
belongs in billing, listing just them, and store should hand out a concrete
type, as the standard library does with io.Reader and its users.

## Reshape store, billing and the fake

Make Store a struct that NewStore returns, and drop the interface and the
mock file in store. In billing, declare small interfaces for what its
functions call and take those as parameters. Then remove the fake methods
billing never calls.
