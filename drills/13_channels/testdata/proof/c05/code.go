package c05

import "time"

func KeepLit(lamp func(on bool), hour func() int) {
	go func() {
		for {
			h := hour()
			lamp(h >= 8 && h < 20)
			time.Sleep(time.Minute)
		}
	}()
}
