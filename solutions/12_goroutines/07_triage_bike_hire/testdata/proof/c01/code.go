package c01

import "sync"

func UpdateLocks(bikes []string, waitTurn func(), send func(batch []string)) {
	var wg sync.WaitGroup
	var batch []string
	for len(bikes) > 0 {
		n := min(20, len(bikes))
		batch, bikes = bikes[:n], bikes[n:]
		wg.Go(func() {
			waitTurn()
			send(batch)
		})
	}
	wg.Wait()
}
