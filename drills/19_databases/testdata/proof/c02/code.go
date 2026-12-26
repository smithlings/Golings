package c02

func Record(temps <-chan float64, stop <-chan struct{}, save func(float64)) {
	for {
		select {
		case t := <-temps:
			save(t)
		case <-stop:
			break
		}
	}
}
