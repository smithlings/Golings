package roster

import (
	"slices"
	"sync"
	"testing"
)

func TestNamesKeepsOrderWhenCallerSorts(t *testing.T) {
	r := New("zed", "amy", "kim")
	got := r.Names()
	slices.Sort(got)
	if want := []string{"amy", "kim", "zed"}; !slices.Equal(got, want) {
		t.Fatalf("sorted copy = %v, want %v", got, want)
	}
	if got, want := r.Names(), []string{"zed", "amy", "kim"}; !slices.Equal(got, want) {
		t.Errorf("Names() after the caller sorted its result = %v, want %v", got, want)
	}
}

func TestNamesOverwrite(t *testing.T) {
	r := New("zed", "amy")
	r.Add("kim")
	got := r.Names()
	got[0] = "nobody"
	if got, want := r.Names(), []string{"zed", "amy", "kim"}; !slices.Equal(got, want) {
		t.Errorf("Names() after the caller overwrote element 0 = %v, want %v", got, want)
	}
}

func TestNamesIsASnapshot(t *testing.T) {
	r := New("zed", "amy")
	before := r.Names()
	r.Add("kim")
	if want := []string{"zed", "amy"}; !slices.Equal(before, want) {
		t.Errorf("a slice returned earlier = %v after Add, want %v", before, want)
	}
	if got, want := r.Names(), []string{"zed", "amy", "kim"}; !slices.Equal(got, want) {
		t.Errorf("Names() = %v, want %v", got, want)
	}
}

func TestEmptyRoster(t *testing.T) {
	if got := New().Names(); len(got) != 0 {
		t.Errorf("Names() of an empty roster = %v, want none", got)
	}
}

func TestConcurrentUse(t *testing.T) {
	r := New("zed", "amy", "kim")
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			names := r.Names()
			slices.Sort(names)
		})
		wg.Go(func() { r.Add("x") })
	}
	wg.Wait()
	if got := r.Names(); len(got) != 23 || got[0] != "zed" {
		t.Errorf("after concurrent use, Names() = %v, want 23 names starting with zed", got)
	}
}
