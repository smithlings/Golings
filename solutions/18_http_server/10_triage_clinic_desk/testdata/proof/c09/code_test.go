package c09

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

type Diary struct {
	mu    sync.Mutex
	slots map[string]string
}

func (d *Diary) Free(slot string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.slots[slot] == ""
}

func (d *Diary) Put(slot, patient string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.slots[slot] = patient
}

// insurer answers once both patients have asked.
type insurer struct{ asked sync.WaitGroup }

func (i *insurer) Covers(context.Context, string) error {
	i.asked.Done()
	i.asked.Wait()
	return nil
}

type Server struct {
	diary   *Diary
	insurer *insurer
}

func TestTwoPatientsGetOneSlot(t *testing.T) {
	s := &Server{diary: &Diary{slots: map[string]string{}}, insurer: &insurer{}}
	s.insurer.asked.Add(2)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /slots/{slot}", s.Reserve)
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, patient := range []string{"ada", "ben"} {
		wg.Go(func() {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest("POST", "/slots/9am?patient="+patient, nil))
			codes[i] = w.Code
		})
	}
	wg.Wait()
	if codes[0] != 201 || codes[1] != 201 || len(s.diary.slots) != 1 {
		t.Errorf("answers %v for %v, want 201 for both", codes, s.diary.slots)
	}
}
