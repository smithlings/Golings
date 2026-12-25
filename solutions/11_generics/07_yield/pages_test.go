package pages

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

var (
	errOffline = errors.New("database is offline")
	errEndless = errors.New("still fetching after 50 pages")
)

// table is a table of rows r0, r1, ... that notes each fetch.
type table struct {
	rows    int
	failAt  int // the fetch with this offset fails, if it is above 0
	fetches []string
}

func (tb *table) fetch(offset, limit int) ([]string, error) {
	tb.fetches = append(tb.fetches, fmt.Sprintf("%d+%d", offset, limit))
	if len(tb.fetches) > 50 {
		panic(errEndless)
	}
	if tb.failAt > 0 && offset == tb.failAt {
		// Some drivers hand over the rows they had read before the failure.
		return []string{"half a page"}, errOffline
	}
	var page []string
	for i := offset; i < min(offset+limit, tb.rows); i++ {
		page = append(page, fmt.Sprintf("r%d", i))
	}
	return page, nil
}

// collect ranges over Rows and stops after most rows, if most is above 0.
func collect(t *testing.T, size, most int, tb *table) (rows []string, errs []error) {
	t.Helper()
	defer func() {
		switch r := recover(); r {
		case nil:
		case errEndless:
			t.Errorf("Rows with size %d does not end: %v", size, errEndless)
		default:
			t.Errorf("Rows kept calling yield after the loop broke: %v", r)
		}
	}()
	for row, err := range Rows(size, tb.fetch) {
		if err != nil {
			errs = append(errs, err)
			continue
		}
		rows = append(rows, row)
		if len(rows) == most {
			break
		}
	}
	return rows, errs
}

func TestAllRows(t *testing.T) {
	for _, tt := range []struct {
		rows    int
		fetches []string
	}{
		{5, []string{"0+2", "2+2", "4+2"}},
		{4, []string{"0+2", "2+2", "4+2"}}, // the last page is empty
		{0, []string{"0+2"}},
	} {
		tb := &table{rows: tt.rows}
		rows, errs := collect(t, 2, 0, tb)
		if len(rows) != tt.rows || len(errs) != 0 {
			t.Errorf("a table with %d rows: got %v with errors %v", tt.rows, rows, errs)
		}
		if !slices.Equal(tb.fetches, tt.fetches) {
			t.Errorf("a table with %d rows, 2 per page: fetched %v (offset+limit), want %v", tt.rows, tb.fetches, tt.fetches)
		}
	}
}

func TestBreakEarly(t *testing.T) {
	for _, tt := range []struct {
		most    int
		fetches []string
	}{
		{1, []string{"0+2"}},
		{2, []string{"0+2"}}, // the last row of a page: the next one is not needed yet
		{3, []string{"0+2", "2+2"}},
	} {
		tb := &table{rows: 100}
		rows, _ := collect(t, 2, tt.most, tb)
		if len(rows) != tt.most || !slices.Equal(tb.fetches, tt.fetches) {
			t.Errorf("a loop that breaks after %d rows: got %v and fetched %v, want the fetches %v", tt.most, rows, tb.fetches, tt.fetches)
		}
	}
}

func TestFetchFails(t *testing.T) {
	tb := &table{rows: 100, failAt: 2}
	rows, errs := collect(t, 2, 0, tb)
	if !slices.Equal(rows, []string{"r0", "r1"}) {
		t.Errorf("rows before the failure = %v, want [r0 r1]", rows)
	}
	if len(errs) != 1 || !errors.Is(errs[0], errOffline) {
		t.Errorf("errors = %v, want %q exactly once", errs, errOffline)
	}
	if want := []string{"0+2", "2+2"}; !slices.Equal(tb.fetches, want) {
		t.Errorf("fetched %v, want %v and nothing after the failure", tb.fetches, want)
	}
}

func TestBreakOnError(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Rows called yield again after the loop had stopped at the error: %v", r)
		}
	}()
	tb := &table{rows: 100, failAt: 2}
	for _, err := range Rows(2, tb.fetch) {
		if err != nil {
			break
		}
	}
}

func TestRangeTwice(t *testing.T) {
	tb := &table{rows: 5}
	all := Rows(2, tb.fetch)
	seen := 0
	for range all {
		if seen++; seen == 3 {
			break // on the second page
		}
	}
	var again []string
	for row := range all {
		again = append(again, row)
	}
	if want := []string{"r0", "r1", "r2", "r3", "r4"}; !slices.Equal(again, want) {
		t.Errorf("the first loop stopped after 3 rows, and the second one over the same iterator got %v, want %v", again, want)
	}
}

func TestBadSize(t *testing.T) {
	for _, size := range []int{0, -1} {
		tb := &table{rows: 5}
		rows, errs := collect(t, size, 0, tb)
		if len(rows) != 0 || len(errs) != 1 || len(tb.fetches) != 0 {
			t.Errorf("Rows with size %d: rows %v, errors %v, %d fetches; want one error and no fetch", size, rows, errs, len(tb.fetches))
		}
	}
}
