package c03

import "sync/atomic"

type Promo struct {
	riders atomic.Int64
}

func (p *Promo) Free() bool {
	return p.riders.Add(1) <= 100
}
