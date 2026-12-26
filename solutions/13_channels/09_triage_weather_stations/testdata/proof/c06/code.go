package c06

import "context"

type question struct {
	station string
	reply   chan Reading
}

func (h *Hub) Ask(ctx context.Context, station string) (Reading, error) {
	reply := make(chan Reading, 1)
	select {
	case h.questions <- question{station, reply}:
	case <-ctx.Done():
		return Reading{}, ctx.Err()
	}
	select {
	case r := <-reply:
		return r, nil
	case <-ctx.Done():
		return Reading{}, ctx.Err()
	}
}

type Reading struct {
	Station string
	Unix    int64
	Celsius float64
}

type Hub struct {
	questions chan question
}
