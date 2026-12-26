// Package loans serves the open loans of the tool shed. The website in front
// of it has already checked who is asking and that they may see the loan.
package loans

import (
	"cmp"
	"encoding/json"
	"net/http"
	"slices"
	"sync"
	"time"
)

const fortnight = 14 // days

// Loan is a tool that a member has at home. The website reads this as JSON,
// and so does the receipt printer on the counter, which is a program of its
// own and looks the fields up by name.
type Loan struct {
	ID       string    `json:"id"`
	Member   string    `json:"member"`
	Tool     string    `json:"tool"`
	Due      time.Time `json:"due_date"`
	Renewals int       `json:"renewals"`
}

// Desk holds the open loans.
type Desk struct {
	now   func() time.Time
	mu    sync.Mutex
	loans map[string]*Loan // by ID
}

// NewDesk returns a desk without loans. now is time.Now outside tests.
func NewDesk(now func() time.Time) *Desk {
	return &Desk{now: now, loans: map[string]*Loan{}}
}

// Lend records that a member has taken a tool home for two weeks.
func (d *Desk) Lend(id, member, tool string) {
	due := d.now().AddDate(0, 0, fortnight)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.loans[id] = &Loan{ID: id, Member: member, Tool: tool, Due: due}
}

// Routes returns the handler for all requests.
func (d *Desk) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /loans/{id}", d.get)
	mux.HandleFunc("POST /loans/{id}/renew", d.renew)
	mux.HandleFunc("GET /members/{member}/loans", d.byMember)
	return mux
}

func (d *Desk) get(w http.ResponseWriter, r *http.Request) {
	var found Loan
	d.mu.Lock()
	loan, ok := d.loans[r.PathValue("id")]
	if ok {
		found = *loan
	}
	d.mu.Unlock()
	if !ok {
		http.Error(w, "no such loan", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, found)
}

// renew gives a member more time with a tool.
func (d *Desk) renew(w http.ResponseWriter, r *http.Request) {
	var renewed Loan
	d.mu.Lock()
	loan, ok := d.loans[r.PathValue("id")]
	if ok {
		loan.Due = loan.Due.AddDate(0, 0, fortnight)
		loan.Renewals++
		renewed = *loan
	}
	d.mu.Unlock()
	if !ok {
		http.Error(w, "no such loan", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, renewed)
}

// byMember lists what a member has at home, with the tool that is due first
// at the top.
func (d *Desk) byMember(w http.ResponseWriter, r *http.Request) {
	member := r.PathValue("member")
	loans := []*Loan{}
	d.mu.Lock()
	for _, l := range d.loans {
		if l.Member == member {
			loans = append(loans, l)
		}
	}
	d.mu.Unlock()
	slices.SortFunc(loans, func(a, b *Loan) int {
		return cmp.Or(a.Due.Compare(b.Due), cmp.Compare(a.ID, b.ID))
	})
	writeJSON(w, http.StatusOK, loans)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
