package c01

import (
	"context"
	"errors"
	"sync"
)

func Station(ctx context.Context, id string) (bikes, docks int, err error) {
	var bikesErr, docksErr error
	var wg sync.WaitGroup
	wg.Go(func() { bikes, bikesErr = count(ctx, "/bikes/at/"+id) })
	wg.Go(func() { docks, docksErr = count(ctx, "/docks/at/"+id) })
	wg.Wait()
	return bikes, docks, errors.Join(bikesErr, docksErr)
}
