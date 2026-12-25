package c02

import "testing"

func TestTheLockIsHeldWhileAsking(t *testing.T) {
	asking, answer := make(chan bool), make(chan int)
	p := &Prices{known: map[string]int{"Harbour": 250}, ask: func(string) (int, error) {
		asking <- true
		return <-answer, nil
	}}
	done := make(chan int)
	go func() {
		cents, _ := p.Of("Airport")
		done <- cents
	}()
	<-asking
	// The first thing Of("Harbour") does is take this lock.
	if p.mu.TryLock() {
		p.mu.Unlock()
		t.Error("the lock is free while a station is being asked")
	}
	answer <- 900
	if got := <-done; got != 900 {
		t.Errorf("Airport = %d", got)
	}
	if got, err := p.Of("Harbour"); got != 250 || err != nil {
		t.Errorf("Harbour = %d, %v", got, err)
	}
}
