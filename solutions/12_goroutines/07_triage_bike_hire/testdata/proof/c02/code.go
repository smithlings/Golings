package c02

import "sync"

type Prices struct {
	mu    sync.Mutex
	known map[string]int
	ask   func(station string) (int, error)
}

func (p *Prices) Of(station string) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if cents, ok := p.known[station]; ok {
		return cents, nil
	}
	cents, err := p.ask(station)
	if err != nil {
		return 0, err
	}
	p.known[station] = cents
	return cents, nil
}
