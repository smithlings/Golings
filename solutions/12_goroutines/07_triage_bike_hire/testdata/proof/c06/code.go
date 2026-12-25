package c06

import (
	"errors"
	"sync"
)

var ErrNoBikes = errors.New("no bikes")

type Station struct {
	mu    sync.Mutex
	bikes int
}

func (s *Station) Rent(charge func() error) error {
	s.mu.Lock()
	if s.bikes == 0 {
		s.mu.Unlock()
		return ErrNoBikes
	}
	s.bikes--
	s.mu.Unlock()

	if err := charge(); err != nil {
		s.mu.Lock()
		s.bikes++
		s.mu.Unlock()
		return err
	}
	return nil
}
