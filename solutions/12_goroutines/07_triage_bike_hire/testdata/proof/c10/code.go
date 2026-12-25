package c10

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
	bikes := s.bikes
	s.mu.Unlock()
	if bikes == 0 {
		return ErrNoBikes
	}

	if err := charge(); err != nil {
		return err
	}

	s.mu.Lock()
	s.bikes--
	s.mu.Unlock()
	return nil
}
